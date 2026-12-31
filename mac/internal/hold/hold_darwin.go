// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package hold

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/netip"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/unix"

	"iter/internal/front"
	"iter/mac/internal/names"
	"iter/mac/internal/road"
	"iter/mac/internal/tool"
)

const (
	pfctl  = "/sbin/pfctl"
	sysctl = "/usr/sbin/sysctl"
	anchor = "com.apple/000.Iter" // the Mac's own rules have a place for others, "com.apple/*", which are read in the order of their names
	fast   = "net.link.generic.system.enable_netagent"
)

// Hold is all that is changed on the Mac while Iter protects it; while it does not, nothing is. What would outlive Iter's own process is
// written down before it is changed, so that the next one can put it right, or go on holding.
type Hold struct {
	path string
	was  state

	on     bool
	fd     int    // Iter's own network card, for as long as the internet is held
	card   string // its name
	server netip.AddrPort
	asks   []netip.Addr
}

type state struct {
	Start string       `json:"start"` // which start of the Mac this was: the next start undoes everything by itself
	Token string       `json:"token"` // by which the packet filter was switched on
	Fast  bool         `json:"fast"`  // the fast road was there before, and is to come back
	Bare  bool         `json:"bare"`  // the Mac's ordinary ways out lead nowhere
	Ways  []road.Way   `json:"ways"`  // these, as they were
	Hosts []netip.Addr `json:"hosts"` // machines that were given a way of their own
}

func start() string { s, _ := unix.Sysctl("kern.bootsessionuuid"); return s }

// New reads what an earlier process may have left.
func New(path string) *Hold {
	h := &Hold{path: path, fd: -1}
	b, err := os.ReadFile(path)
	if err != nil {
		return h
	}
	if json.Unmarshal(b, &h.was) != nil || h.was.Start == "" || h.was.Start != start() {
		h.was = state{} // of another start of the Mac, or of an older Iter: nothing of it can be gone on with
		_, _ = tool.Run("", pfctl, "-a", anchor, "-F", "all")
		names.Untell()
		_ = os.Remove(path)
	}
	return h
}

// Running says whether the internet is held already, by an earlier process that did not let go.
func (h *Hold) Running() bool { return h.was.Start != "" }

func (h *Hold) write() error {
	b, err := json.Marshal(h.was)
	if err != nil {
		return err
	}
	new := h.path + ".new"
	if err := os.WriteFile(new, b, 0o600); err != nil {
		return err
	}
	return os.Rename(new, h.path)
}

func load(rules string) error {
	_, err := tool.Run(rules, pfctl, "-o", "none", "-a", anchor, "-f", "-")
	return err
}

// On says whether the internet is held.
func (h *Hold) On() bool { return h.on }

// Bare says whether the Mac's ordinary ways out lead nowhere at this moment.
func (h *Hold) Bare() bool { return h.on && h.was.Bare }

// Begin holds the internet.
func (h *Hold) Begin() (err error) {
	if h.on {
		return nil
	}
	defer func() {
		if err != nil {
			h.End()
		}
	}()
	if h.fd, h.card, err = utun(); err != nil {
		return err
	}
	if h.was.Start = start(); h.was.Start == "" {
		return errors.New("the Mac does not say when it was started")
	}
	road1 := false // Apple's own network library takes a fast road, past the packet filter: nothing is to begin there from now on
	if n, e := unix.SysctlUint32(fast); e == nil && n != 0 {
		h.was.Fast, road1 = true, true
	}
	if err = h.write(); err != nil {
		return err
	}
	if road1 {
		if _, e := tool.Run("", sysctl, fast+"=0"); e != nil {
			log.Println("fast road:", e)
		}
	}
	h.strip() // before the tunnel's own ways are laid: laying them unties the older connections from the Mac's table, and they hear no more of it
	var before int
	var unknown, dressed error
	var beside sync.WaitGroup
	beside.Go(func() { before, unknown = flows() })
	beside.Go(func() { dressed = h.dress() })
	if err = h.load(); err == nil {
		err = h.lock()
	}
	beside.Wait()
	if err = errors.Join(err, dressed); err != nil {
		return err
	}
	log.Println("connections of the fast road:", before, unknown, "ways turned:", len(h.was.Ways))
	if before == 0 && unknown == nil {
		h.back()
		if err = h.write(); err != nil {
			return err
		}
	}
	h.on = true
	if err = h.sure(); err == nil {
		err = names.Tell(front.Names)
	}
	if err != nil {
		return err
	}
	names.Fresh()
	return nil
}

// flows counts the connections that go past the packet filter.
func flows() (int, error) {
	s, err := tool.Run("", "/usr/sbin/skywalkctl", "flow", "-n")
	if err != nil {
		return 0, err
	}
	return old(s)
}

// utun makes Iter's own network card. It is there for as long as its file is open, and with it go its addresses and the ways into it.
func utun() (int, string, error) {
	fd, err := unix.Socket(unix.AF_SYSTEM, unix.SOCK_DGRAM, 2)
	if err != nil {
		return -1, "", err
	}
	unix.CloseOnExec(fd)
	info := &unix.CtlInfo{}
	copy(info.Name[:], "com.apple.net.utun_control")
	name := ""
	if err = unix.IoctlCtlInfo(fd, info); err == nil {
		err = unix.Connect(fd, &unix.SockaddrCtl{ID: info.Id})
	}
	if err == nil {
		err = unix.SetNonblock(fd, true)
	}
	if err == nil {
		name, err = unix.GetsockoptString(fd, 2, 2)
	}
	if err != nil {
		_ = unix.Close(fd)
		return -1, "", fmt.Errorf("a network card of Iter's own: %w", err)
	}
	return fd, name, nil
}

// dress gives the card its addresses, and sends everything into it but what is at home.
func (h *Hold) dress() error {
	for _, a := range front.Own {
		say := []string{h.card, "inet", a.String(), a.Addr().String(), "alias"}
		if a.Addr().Is6() {
			say = []string{h.card, "inet6", a.String(), "alias"}
		}
		if _, err := tool.Run("", "/sbin/ifconfig", say...); err != nil {
			return err
		}
	}
	if _, err := tool.Run("", "/sbin/ifconfig", h.card, "mtu", fmt.Sprint(front.MTU), "up"); err != nil {
		return err
	}
	c, err := net.InterfaceByName(h.card)
	if err != nil {
		return err
	}
	nobody := netip.MustParsePrefix("240.0.0.0/4") // addresses that belong to no one
	for _, w := range front.Ways() {
		if nobody.Overlaps(w) {
			continue
		}
		if err := road.Lead(c.Index, w); err != nil && !errors.Is(err, unix.EEXIST) {
			return fmt.Errorf("a way to %v: %w", w, err)
		}
	}
	return nil
}

// load lays the rules, all in one moment, in the place of those there were.
func (h *Hold) load() error { return load(rules(h.card, h.server, h.asks)) }

// lock switches the packet filter on, with a token of Iter's own: the filter stays on for as long as anyone holds one.
func (h *Hold) lock() error {
	said, err := tool.Run("", pfctl, "-E")
	if err != nil {
		return err
	}
	token := ""
	for _, l := range strings.Split(said, "\n") {
		if k, v, ok := strings.Cut(l, ":"); ok && strings.TrimSpace(k) == "Token" {
			token = strings.TrimSpace(v)
		}
	}
	if token == "" {
		return errors.New("the packet filter gave no token: " + strings.TrimSpace(said))
	}
	last := h.was.Token
	h.was.Token = token
	if err := h.write(); err != nil {
		return err
	}
	if last != "" {
		_, _ = tool.Run("", pfctl, "-X", last)
	}
	return nil
}

// sure makes sure that the Mac reads Iter's rules, and has what another rule once allowed judged anew.
func (h *Hold) sure() error {
	main, err := tool.Run("", pfctl, "-s", "rules")
	if err != nil {
		return err
	}
	if !strings.Contains(main, `anchor "com.apple/*"`) {
		return errors.New("the rules of this Mac's packet filter were changed: Iter's have no place in them")
	}
	_, _ = tool.Run("", pfctl, "-F", "states")
	return nil
}

// strip has the Mac's ordinary ways out lead nowhere (road.Turn). The connections that were open on the fast road before Iter took hold
// have no other judge. A way that cannot be turned is taken away, and its next machine forgotten: that stops those of them that are
// speaking at that moment.
func (h *Hold) strip() {
	list := road.Whole()
	for _, w := range list {
		h.was.Ways = append(slices.DeleteFunc(h.was.Ways, func(o road.Way) bool { // of the two kinds of address, each has one way for all
			return o.Six == w.Six && o.Scoped == w.Scoped && (o.Card == w.Card || !w.Scoped)
		}), w)
	}
	h.was.Bare = true
	if err := h.write(); err != nil {
		log.Println("written down:", err)
		return
	}
	road.Turn(list)
	for _, w := range road.Whole() {
		road.Unlearn(w.Card, w.Gate)
		err := w.Drop()
		road.Unlearn(w.Card, w.Gate)
		log.Println("a way out is taken away:", w.Name, w.Six, w.Scoped, err)
		if i := slices.IndexFunc(h.was.Ways, w.Same); i >= 0 {
			h.was.Ways[i].Gone = err == nil
		}
	}
	h.trim()
	h.host()
}

// trim forgets the ways that the Mac itself has taken away since they were turned: it is on another network, or on none.
func (h *Hold) trim() {
	away := road.Away()
	h.was.Ways = slices.DeleteFunc(h.was.Ways, func(w road.Way) bool { return !w.Gone && !slices.ContainsFunc(away, w.Same) })
}

// host gives the server a way of its own, while the ordinary ones lead nowhere.
func (h *Hold) host() {
	if !h.was.Bare {
		return
	}
	h.unhost()
	for _, a := range append([]netip.Addr{h.server.Addr()}, h.asks...) {
		if a.IsValid() && !beside(a) {
			h.was.Hosts = append(h.was.Hosts, a)
		}
	}
	_ = h.write()
	for _, a := range h.was.Hosts {
		if w := h.way(a.Is6()); w.Card != 0 {
			if err := w.Host(a); err != nil {
				log.Println("a way to the server:", err)
			}
		}
	}
}

func (h *Hold) unhost() {
	for _, a := range h.was.Hosts {
		_ = road.Unhost(a)
	}
	h.was.Hosts = h.was.Hosts[:0]
}

// back gives the Mac its ordinary ways out again. The packet filter still holds whatever would take them.
func (h *Hold) back() {
	h.unhost()
	if h.was.Bare {
		road.Return(h.was.Ways)
	}
	h.was.Bare, h.was.Ways = false, nil
}

// way is the one of the ways turned that the Mac itself would have taken.
func (h *Hold) way(six bool) road.Way {
	stands := func(scoped bool) []road.Way {
		return slices.DeleteFunc(slices.Clone(h.was.Ways), func(w road.Way) bool { return w.Scoped != scoped || !w.Stands() })
	}
	return road.Real(append(stands(false), stands(true)...), six)
}

// beside says whether an address is one the Mac reaches without its ordinary ways out: a place on its own network, or in the Mac itself.
func beside(a netip.Addr) bool {
	if a = a.WithZone("").Unmap(); a.IsLoopback() || a.IsLinkLocalUnicast() {
		return true
	}
	list, _ := net.InterfaceAddrs()
	return slices.ContainsFunc(list, func(n net.Addr) bool {
		p, err := netip.ParsePrefix(n.String())
		return err == nil && p.Contains(a)
	})
}

// Ways is the ways out of the Mac, but for Iter's own: those in its table, and those that were turned, as they were.
func (h *Hold) Ways() []road.Way {
	out := road.Ways(h.card)
	for _, w := range h.was.Ways {
		if !w.Scoped && w.Stands() {
			out = append(out, w)
		}
	}
	return out
}

// Server says where the sealed packets go from now on.
func (h *Hold) Server(a netip.AddrPort) error {
	h.server = a
	if !h.on {
		return errors.New("nothing is held")
	}
	h.host()
	return h.load()
}

// Ask lets Iter itself ask some name servers of the network's own, until the function it gives is called.
func (h *Hold) Ask(list []netip.Addr) func() {
	set := func(l []netip.Addr) {
		if h.asks = l; h.on {
			h.host()
			if err := h.load(); err != nil {
				log.Println("rules:", err)
			}
		}
	}
	set(list)
	return func() { set(nil) }
}

// Twin is another end of Iter's own network card, for one tunnel.
func (h *Hold) Twin() (int, error) {
	if !h.on {
		return -1, errors.New("nothing is held")
	}
	return unix.FcntlInt(uintptr(h.fd), unix.F_DUPFD_CLOEXEC, 0)
}

// Changed is called when the Mac's table has changed: a way that the Mac lays anew while its ordinary ones lead nowhere is turned too.
func (h *Hold) Changed() {
	if !h.Bare() {
		return
	}
	if again := road.Whole(); len(again) > 0 {
		for _, w := range again {
			log.Println("a way out was laid anew:", w.Name, w.Gate, w.Six, w.Scoped)
		}
		h.strip()
		return
	}
	if n := len(h.was.Ways); n > 0 {
		if h.trim(); len(h.was.Ways) < n {
			_ = h.write()
		}
	}
}

// Look makes sure, now and then, that the block still stands, whatever another program may have changed, and gives the Mac its ordinary
// ways back once no connection of the fast road is left. It says how soon to look again.
func (h *Hold) Look() time.Duration {
	if !h.on {
		return 0
	}
	state, _ := tool.Run("", pfctl, "-s", "info")
	mine, _ := tool.Run("", pfctl, "-a", anchor, "-s", "rules")
	if !strings.Contains(state, "Status: Enabled") || !strings.Contains(mine, "block drop in quick all") {
		log.Println("the block was gone")
		if err := errors.Join(h.load(), h.lock()); err != nil {
			log.Println("the block:", err)
		}
	}
	if !names.Stands() {
		log.Println("the names were gone")
		if err := names.Tell(front.Names); err != nil {
			log.Println(err)
		}
	}
	if h.was.Bare {
		n, err := flows()
		if err != nil || n > 0 {
			return 10 * time.Second
		}
		log.Println("no connection of the fast road is left: the Mac has its ordinary ways again")
		h.back()
		_ = h.write()
	}
	return 30 * time.Second
}

// End lets the internet go, and leaves the Mac as it was.
func (h *Hold) End() {
	if h.fd >= 0 {
		_ = unix.Close(h.fd)
	}
	h.on, h.fd, h.card, h.server, h.asks = false, -1, "", netip.AddrPort{}, nil
	if h.was.Start == "" {
		return
	}
	names.Untell()
	h.back()
	if _, err := tool.Run("", pfctl, "-a", anchor, "-F", "all"); err != nil {
		log.Println("rules:", err)
	}
	if h.was.Token != "" {
		_, _ = tool.Run("", pfctl, "-X", h.was.Token)
	}
	if h.was.Fast {
		_, _ = tool.Run("", sysctl, fast+"=1")
	}
	h.was = state{}
	_ = os.Remove(h.path)
}
