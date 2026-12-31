// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package road

import (
	"testing"

	"golang.org/x/net/route"
	"golang.org/x/sys/unix"
)

// The machine that is not there must be written down without a number, and with room for one: with a number, even an empty one, connections
// of Apple's fast road go on by the machine they remember, past the tunnel.
func TestTheMachineThatIsNotThereHasNoNumber(t *testing.T) {
	for _, six := range []bool{false, true} {
		b, err := unnumbered(5, six)
		if err != nil {
			t.Fatal(six, err)
		}
		list, err := route.ParseRIB(route.RIBTypeRoute, b)
		if err != nil || len(list) != 1 {
			t.Fatal(six, "it is not read back as one message:", len(list), err)
		}
		m := list[0].(*route.RouteMessage)
		if m.Type != unix.RTM_ADD || m.Index != 5 || m.Flags&(unix.RTF_HOST|unix.RTF_IFSCOPE|unix.RTF_STATIC|unix.RTF_UP) != unix.RTF_HOST|unix.RTF_IFSCOPE|unix.RTF_STATIC|unix.RTF_UP {
			t.Fatal(six, "it is another message:", m.Type, m.Index, m.Flags)
		}
		if a := address(m.Addrs[unix.RTAX_DST]); a.WithZone("") != nowhere(six) {
			t.Fatal(six, "it is for another machine:", a)
		}
		l, ok := m.Addrs[unix.RTAX_GATEWAY].(*route.LinkAddr)
		if !ok || l.Index != 5 || len(l.Addr) != 0 || l.Name != "" {
			t.Fatal(six, "it has a number:", m.Addrs[unix.RTAX_GATEWAY])
		}
		at := unix.SizeofRtMsghdr + unix.SizeofSockaddrInet4
		if six {
			at = unix.SizeofRtMsghdr + unix.SizeofSockaddrInet6
		}
		if b[at] != unix.SizeofSockaddrDatalink {
			t.Fatal(six, "it has no room for a number:", b[at])
		}
	}
}
