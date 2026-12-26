// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package firewall

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"net/netip"
	"runtime"
	"strings"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Hold is Iter's block. While it stands, nothing leaves this device but the tunnel's own sealed traffic, what goes through the tunnel,
// and what goes to devices at home. It belongs to the program that owns the tunnel, not to the tunnel, so it stands while a tunnel is
// opened, changed or lost. It goes when it is let go, or when that program ends.
//
// It judges twice. The first judge knows which program speaks, but looks at a connection only when it is made, and again after the rules
// have changed; one packet of a connection older than Iter was seen to leave in the instant in which that connection was ended. The second
// looks at every single packet that leaves, and lets pass only what goes to the tunnel's server, through the tunnel, or to devices at home.
type Hold struct {
	session uintptr
	base    *baseObjects
	through uint64         // the network interface of the tunnel
	server  netip.AddrPort // where the tunnel's sealed packets go
	ids     [3][]uint64    // the rules that come and go
}

const (
	byTunnel = iota
	toServer
	forNames
)

var deleteFilter = windows.NewLazySystemDLL("fwpuclnt.dll").NewProc("FwpmFilterDeleteById0")

// serviceSID is the name Windows gives a service among those who may do things (what "sc showsid" prints).
func serviceSID(name string) (string, error) {
	var b []byte
	for _, u := range utf16.Encode([]rune(strings.ToUpper(name))) {
		b = append(b, byte(u), byte(u>>8))
	}
	h := sha1.Sum(b)
	s := "S-1-5-80"
	for i := 0; i < 20; i += 4 {
		s += fmt.Sprintf("-%d", binary.LittleEndian.Uint32(h[i:]))
	}
	return s, nil
}

// NewHold holds everything. This same program file, run as the service named tunnel, may reach the VPN company's server; run as the
// service named owner, it may look up that server's name.
func NewHold(owner, tunnel string) (*Hold, error) {
	session, err := createWfpSession("Iter")
	if err != nil {
		return nil, wrapErr(err)
	}
	h := &Hold{session: session}
	if err := runTransaction(session, func(session uintptr) (err error) { return h.fill(owner, tunnel) }); err != nil {
		_ = fwpmEngineClose0(session)
		return nil, wrapErr(err)
	}
	return h, nil
}

func (h *Hold) fill(owner, tunnel string) error {
	var err error
	if h.base, err = registerBaseObjects(h.session, "Iter", ^uint16(0)-1); err != nil {
		return err
	}
	app, err := getCurrentProcessAppID()
	if err != nil {
		return err
	}
	defer fwpmFreeMemory0(unsafe.Pointer(&app))
	for _, w := range []struct {
		service, name string
		more          []wtFwpmFilterCondition0
	}{
		{tunnel, "Permit the tunnel's own traffic", nil},
		{owner, "Permit looking up the server's name", []wtFwpmFilterCondition0{equal(cFWPM_CONDITION_IP_REMOTE_PORT, cFWP_UINT16, 53)}},
	} {
		text, _ := serviceSID(w.service)
		sid, err := windows.StringToSid(text)
		if err != nil {
			return err
		}
		sd, err := matchSecurityDescriptor(sid)
		if err != nil {
			return err
		}
		blob := &wtFwpByteBlob{sd.Length(), (*byte)(unsafe.Pointer(sd))}
		conditions := append([]wtFwpmFilterCondition0{
			equal(cFWPM_CONDITION_ALE_APP_ID, cFWP_BYTE_BLOB_TYPE, uintptr(unsafe.Pointer(app))),
			equal(cFWPM_CONDITION_ALE_USER_ID, cFWP_SECURITY_DESCRIPTOR_TYPE, uintptr(unsafe.Pointer(blob))),
		}, w.more...)
		_, err = add(h.session, h.base, w.name, all(both4, both6), 15, insist, conditions)
		runtime.KeepAlive(blob)
		runtime.KeepAlive(sd)
		if err != nil {
			return err
		}
	}
	for _, rule := range []func() error{
		func() error { return blockDNS(nil, h.session, h.base, 14, 13) },
		func() error { return permitLoopback(h.session, h.base, 12) },
		func() error { return permitDHCPIPv4(h.session, h.base, 11) },
		func() error { return permitDHCPIPv6(h.session, h.base, 11) },
		func() error { return permitNdp(h.session, h.base, 11) },
		func() error { return permitHome(h.session, h.base, 11, all(both4, out4), all(both6, out6)) },
		func() error { return blockAll(h.session, h.base, 0) },
		h.packets,
	} {
		if err := rule(); err != nil {
			return err
		}
	}
	return nil
}

// names are packets that ask for the name of a site.
func names() []wtFwpmFilterCondition0 {
	return []wtFwpmFilterCondition0{ // two conditions on one field: either of them
		equal(cFWPM_CONDITION_IP_PROTOCOL, cFWP_UINT8, uintptr(cIPPROTO_UDP)), equal(cFWPM_CONDITION_IP_PROTOCOL, cFWP_UINT8, uintptr(cIPPROTO_TCP)),
		equal(cFWPM_CONDITION_IP_REMOTE_PORT, cFWP_UINT16, 53),
	}
}

// packets are the rules for single packets that always stand (those for devices at home are put with the others').
func (h *Hold) packets() error {
	if _, err := add(h.session, h.base, "Refuse packets that ask for names", all(out4, out6), 13, refuse, names()); err != nil {
		return err
	}
	loopback := []wtFwpmFilterCondition0{{fieldKey: cFWPM_CONDITION_FLAGS, matchType: cFWP_MATCH_FLAGS_ALL_SET,
		conditionValue: wtFwpConditionValue0{_type: cFWP_UINT32, value: uintptr(cFWP_CONDITION_FLAG_IS_LOOPBACK)}}}
	if _, err := add(h.session, h.base, "Permit packets inside this device", all(out4, out6), 12, permit, loopback); err != nil {
		return err
	}
	neighbours := []wtFwpmFilterCondition0{equal(cFWPM_CONDITION_IP_PROTOCOL, cFWP_UINT8, uintptr(cIPPROTO_ICMPV6))}
	for kind := uintptr(133); kind <= 137; kind++ {
		neighbours = append(neighbours, equal(cFWPM_CONDITION_ICMP_TYPE, cFWP_UINT16, kind))
	}
	if _, err := add(h.session, h.base, "Permit packets that find the devices beside this one (IPv6)", out6, 11, permit, neighbours); err != nil {
		return err
	}
	_, err := add(h.session, h.base, "Refuse every other packet", all(out4, out6), 0, refuse, nil)
	return err
}

// swap puts new rules in the place of the ones of the same kind, with no moment between them.
func (h *Hold) swap(kind int, put func() ([]uint64, error)) error {
	old := h.ids[kind]
	ids, err := put()
	h.ids[kind] = ids
	for _, id := range old {
		_, _, _ = deleteFilter.Call(h.session, uintptr(id))
	}
	return err
}

func nothing() ([]uint64, error) { return nil, nil }

// Through lets traffic pass by one network interface, the tunnel's (0: by none).
func (h *Hold) Through(luid uint64) error {
	if luid == h.through {
		return nil
	}
	h.through = 0
	if luid == 0 {
		return h.swap(byTunnel, nothing)
	}
	at := &luid
	err := h.swap(byTunnel, func() ([]uint64, error) {
		return add(h.session, h.base, "Permit what goes through the tunnel", all(both4, both6, out4, out6), 14, permit,
			[]wtFwpmFilterCondition0{equal(cFWPM_CONDITION_IP_LOCAL_INTERFACE, cFWP_UINT64, uintptr(unsafe.Pointer(at)))})
	})
	runtime.KeepAlive(at)
	if err == nil {
		h.through = luid
	}
	return err
}

// Server lets the tunnel's sealed packets go to one address (an empty one: to none). That it is the tunnel that sends them, the other
// judge sees to.
func (h *Hold) Server(at netip.AddrPort) error {
	at = netip.AddrPortFrom(at.Addr().Unmap(), at.Port())
	if at == h.server {
		return nil
	}
	h.server = netip.AddrPort{}
	if !at.IsValid() {
		return h.swap(toServer, nothing)
	}
	conditions, layers := []wtFwpmFilterCondition0{
		equal(cFWPM_CONDITION_IP_PROTOCOL, cFWP_UINT8, uintptr(cIPPROTO_UDP)), equal(cFWPM_CONDITION_IP_REMOTE_PORT, cFWP_UINT16, uintptr(at.Port())),
	}, out4
	six := &wtFwpByteArray16{}
	if at.Addr().Is4() {
		four := at.Addr().As4()
		conditions = append(conditions, equal(cFWPM_CONDITION_IP_REMOTE_ADDRESS, cFWP_UINT32, uintptr(binary.BigEndian.Uint32(four[:]))))
	} else {
		six.byteArray16, layers = at.Addr().As16(), out6
		conditions = append(conditions, equal(cFWPM_CONDITION_IP_REMOTE_ADDRESS, cFWP_BYTE_ARRAY16_TYPE, uintptr(unsafe.Pointer(six))))
	}
	err := h.swap(toServer, func() ([]uint64, error) {
		return add(h.session, h.base, "Permit the tunnel's sealed packets", layers, 14, permit, conditions)
	})
	runtime.KeepAlive(six)
	if err == nil {
		h.server = at
	}
	return err
}

// Names lets questions for names out while Iter looks for its server's address, and no longer. That it is Iter that asks, the other judge
// sees to.
func (h *Hold) Names(on bool) error {
	if !on {
		return h.swap(forNames, nothing)
	}
	return h.swap(forNames, func() ([]uint64, error) {
		return add(h.session, h.base, "Permit asking for the server's address", all(out4, out6), 14, permit, names())
	})
}

// Release lets everything go.
func (h *Hold) Release() {
	if h.session != 0 {
		_ = fwpmEngineClose0(h.session)
		h.session = 0
	}
}
