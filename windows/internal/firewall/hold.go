// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package firewall

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"runtime"
	"strings"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Hold is Iter's block. While it stands, nothing leaves this device but the tunnel's own sealed traffic, what goes through the tunnel,
// and what goes to devices at home. It belongs to the program that owns the tunnel, not to the tunnel, so it stands while a tunnel is
// opened, changed or lost. It goes when it is let go, or when that program ends.
type Hold struct {
	session uintptr
	base    *baseObjects
	through uint64
	ids     []uint64
}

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
		_, err = add(h.session, h.base, w.name, append(append([]windows.GUID{}, both4...), both6...), 15, true, conditions)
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
		func() error { return permitHome(h.session, h.base, 11) },
		func() error { return blockAll(h.session, h.base, 0) },
	} {
		if err := rule(); err != nil {
			return err
		}
	}
	return nil
}

// Through lets traffic pass by one network interface, the tunnel's (0: by none).
func (h *Hold) Through(luid uint64) error {
	if luid == h.through {
		return nil
	}
	for _, id := range h.ids {
		_, _, _ = deleteFilter.Call(h.session, uintptr(id))
	}
	h.ids, h.through = nil, 0
	if luid == 0 {
		return nil
	}
	at := &luid
	ids, err := add(h.session, h.base, "Permit what goes through the tunnel", append(append([]windows.GUID{}, both4...), both6...), 14, false,
		[]wtFwpmFilterCondition0{equal(cFWPM_CONDITION_IP_LOCAL_INTERFACE, cFWP_UINT64, uintptr(unsafe.Pointer(at)))})
	runtime.KeepAlive(at)
	h.ids = ids
	if err == nil {
		h.through = luid
	}
	return err
}

// Release lets everything go.
func (h *Hold) Release() {
	if h.session != 0 {
		_ = fwpmEngineClose0(h.session)
		h.session = 0
	}
}
