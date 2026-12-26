// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package machine

import (
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.zx2c4.com/wireguard/windows/tunnel/winipcfg"

	"iter/internal/brain"
	"iter/windows/internal/tunnel"
)

// Windows' Network List Manager, which knows each network by name and whether the internet is reached through it. The numbers are the
// places of its functions (netlistmgr.h).
var (
	createInstance = windows.NewLazySystemDLL("ole32.dll").NewProc("CoCreateInstance")
	freeString     = windows.NewLazySystemDLL("oleaut32.dll").NewProc("SysFreeString")
	listClass      = windows.GUID{Data1: 0xdcb00c01, Data2: 0x570f, Data3: 0x4a9b, Data4: [8]byte{0x8d, 0x69, 0x19, 0x9f, 0xdb, 0xa5, 0x72, 0x3b}}
	listFace       = windows.GUID{Data1: 0xdcb00000, Data2: 0x570f, Data3: 0x4a9b, Data4: [8]byte{0x8d, 0x69, 0x19, 0x9f, 0xdb, 0xa5, 0x72, 0x3b}}
)

const (
	release                    = 2
	listConnections            = 9
	connectionsNext            = 8
	connectionNetwork          = 7
	connectionInternet         = 8
	connectionAdapter          = 12
	networkName                = 7
	networkID                  = 11
	wirelessLAN                = 71
	everyServer        uintptr = 0x17 // CLSCTX_ALL
)

type object struct{ table *[32]uintptr }

func (o *object) call(n int, a ...uintptr) error {
	r, _, _ := syscall.SyscallN(o.table[n], append([]uintptr{uintptr(unsafe.Pointer(o))}, a...)...)
	if int32(r) < 0 {
		return syscall.Errno(uint32(r))
	}
	return nil
}

func (o *object) done() { _, _, _ = syscall.SyscallN(o.table[release], uintptr(unsafe.Pointer(o))) }

// Networks gives the network this computer reaches the world by: a real one, never a VPN's.
func Networks() brain.Net {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := windows.CoInitializeEx(0, windows.COINIT_MULTITHREADED); err == nil || err == syscall.Errno(1) {
		defer windows.CoUninitialize()
	}
	var list *object
	r, _, _ := createInstance.Call(uintptr(unsafe.Pointer(&listClass)), 0, everyServer, uintptr(unsafe.Pointer(&listFace)), uintptr(unsafe.Pointer(&list)))
	if int32(r) < 0 || list == nil {
		return brain.Net{}
	}
	defer list.done()
	var each *object
	if list.call(listConnections, uintptr(unsafe.Pointer(&each))) != nil || each == nil {
		return brain.Net{}
	}
	defer each.done()
	var best brain.Net
	weight := -1
	for {
		var c *object
		var n uint32
		if each.call(connectionsNext, 1, uintptr(unsafe.Pointer(&c)), uintptr(unsafe.Pointer(&n))) != nil || n == 0 || c == nil {
			return best
		}
		if net, w := connection(c); w > weight {
			best, weight = net, w
		}
		c.done()
	}
}

func connection(c *object) (brain.Net, int) {
	var adapter windows.GUID
	if c.call(connectionAdapter, uintptr(unsafe.Pointer(&adapter))) != nil || adapter == tunnel.GUID {
		return brain.Net{}, -1
	}
	luid, err := winipcfg.LUIDFromGUID(&adapter)
	if err != nil {
		return brain.Net{}, -1
	}
	row, err := luid.Interface()
	if err != nil || row.OperStatus != winipcfg.IfOperStatusUp || isVPN(row) {
		return brain.Net{}, -1
	}
	var yes int16
	_ = c.call(connectionInternet, uintptr(unsafe.Pointer(&yes)))
	net := brain.Net{Wifi: row.Type == wirelessLAN, Internet: yes != 0}
	var of *object
	if c.call(connectionNetwork, uintptr(unsafe.Pointer(&of))) == nil && of != nil {
		var name *uint16
		if of.call(networkName, uintptr(unsafe.Pointer(&name))) == nil && name != nil {
			net.Name = windows.UTF16PtrToString(name)
			_, _, _ = freeString.Call(uintptr(unsafe.Pointer(name)))
		}
		var id windows.GUID
		if of.call(networkID, uintptr(unsafe.Pointer(&id))) == nil {
			net.ID = id.String()
		}
		of.done()
	}
	weight := 0
	if net.Internet {
		weight += 2
	}
	if !net.Wifi { // with a cable and Wi-Fi at once, Windows uses the cable
		weight++
	}
	return net, weight
}

// Watch calls f whenever the network may have changed.
func Watch(f func()) error {
	if _, err := winipcfg.RegisterRouteChangeCallback(func(winipcfg.MibNotificationType, *winipcfg.MibIPforwardRow2) { f() }); err != nil {
		return err
	}
	_, err := winipcfg.RegisterInterfaceChangeCallback(func(winipcfg.MibNotificationType, *winipcfg.MibIPInterfaceRow) { f() })
	return err
}
