// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package firewall

import (
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The addresses of a home network: the private ranges, the ones a device gives itself, and what is said to every device at once. None
// of them is ever an address on the internet.
var (
	home4 = [...]wtFwpV4AddrAndMask{
		{0x0a000000, 0xff000000}, // 10.0.0.0/8
		{0xac100000, 0xfff00000}, // 172.16.0.0/12
		{0xc0a80000, 0xffff0000}, // 192.168.0.0/16
		{0xa9fe0000, 0xffff0000}, // 169.254.0.0/16
		{0xe0000000, 0xf0000000}, // 224.0.0.0/4
		{0xffffffff, 0xffffffff}, // 255.255.255.255
	}
	home6 = [...]wtFwpV6AddrAndMask{
		{[16]uint8{0xfe, 0x80}, 10},
		{[16]uint8{0xfc}, 7},
		{[16]uint8{0xff, 0x02}, 16},
		{[16]uint8{0xff, 0x05}, 16},
	}
)

// Where a connection is judged, on its way out and on its way in: once, when it is made, and once more when the rules have changed.
var both4 = []windows.GUID{cFWPM_LAYER_ALE_AUTH_CONNECT_V4, cFWPM_LAYER_ALE_AUTH_RECV_ACCEPT_V4}
var both6 = []windows.GUID{cFWPM_LAYER_ALE_AUTH_CONNECT_V6, cFWPM_LAYER_ALE_AUTH_RECV_ACCEPT_V6}

// Where every single packet is judged on its way out, whatever it belongs to. Here Windows no longer says which program sends it.
var out4 = []windows.GUID{cFWPM_LAYER_OUTBOUND_TRANSPORT_V4}
var out6 = []windows.GUID{cFWPM_LAYER_OUTBOUND_TRANSPORT_V6}

func all(lists ...[]windows.GUID) (out []windows.GUID) {
	for _, l := range lists {
		out = append(out, l...)
	}
	return
}

type verdict int

const (
	permit verdict = iota
	insist         // permit, and no other program's rule may say otherwise
	refuse
)

// add puts one rule in each layer, and says by what numbers they can be taken out again.
func add(session uintptr, base *baseObjects, name string, layers []windows.GUID, weight uint8, v verdict, conditions []wtFwpmFilterCondition0) ([]uint64, error) {
	about, err := createWtFwpmDisplayData0(name, "")
	if err != nil {
		return nil, wrapErr(err)
	}
	var ids []uint64
	for _, layer := range layers {
		f := wtFwpmFilter0{
			displayData: *about, providerKey: &base.provider, layerKey: layer, subLayerKey: base.filters, weight: filterWeight(weight),
			action: wtFwpmAction0{_type: cFWP_ACTION_PERMIT},
		}
		if len(conditions) > 0 {
			f.numFilterConditions, f.filterCondition = uint32(len(conditions)), &conditions[0]
		}
		switch v {
		case insist:
			f.flags = cFWPM_FILTER_FLAG_CLEAR_ACTION_RIGHT
		case refuse:
			f.action._type = cFWP_ACTION_BLOCK
		}
		var id uint64
		if err := fwpmFilterAdd0(session, &f, 0, &id); err != nil {
			return ids, wrapErr(err)
		}
		ids = append(ids, id)
	}
	runtime.KeepAlive(conditions)
	return ids, nil
}

func equal(key windows.GUID, kind wtFwpDataType, value uintptr) wtFwpmFilterCondition0 {
	return wtFwpmFilterCondition0{fieldKey: key, matchType: cFWP_MATCH_EQUAL, conditionValue: wtFwpConditionValue0{_type: kind, value: value}}
}

// permitHome lets printers, speakers and the other devices of the person's own network be reached as before. (Names of sites are not:
// the rule that keeps them in the tunnel weighs more.)
func permitHome(session uintptr, base *baseObjects, weight uint8, layers4, layers6 []windows.GUID) error {
	var c4, c6 []wtFwpmFilterCondition0 // several conditions on one field: any of them
	for i := range home4 {
		c4 = append(c4, equal(cFWPM_CONDITION_IP_REMOTE_ADDRESS, cFWP_V4_ADDR_MASK, uintptr(unsafe.Pointer(&home4[i]))))
	}
	for i := range home6 {
		c6 = append(c6, equal(cFWPM_CONDITION_IP_REMOTE_ADDRESS, cFWP_V6_ADDR_MASK, uintptr(unsafe.Pointer(&home6[i]))))
	}
	if _, err := add(session, base, "Permit devices at home (IPv4)", layers4, weight, permit, c4); err != nil {
		return err
	}
	_, err := add(session, base, "Permit devices at home (IPv6)", layers6, weight, permit, c6)
	return err
}
