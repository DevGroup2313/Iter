// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package names

import (
	"fmt"
	"strings"
	"testing"
)

const said = `DNS configuration

resolver #1
  nameserver[0] : 198.18.0.2
  nameserver[1] : 198.18.0.3
  flags    : Supplemental, Request A records
  reach    : 0x00000002 (Reachable)
  order    : 101400

resolver #2
  search domain[0] : lan
  nameserver[0] : 192.168.64.1
  nameserver[1] : fe80::1%en0
  if_index : 7 (en0)
  flags    : Request A records
  reach    : 0x00020002 (Reachable,Directly Reachable Address)
  order    : 200000

resolver #3
  domain   : local
  options  : mdns
  timeout  : 5
  flags    : Request A records
  reach    : 0x00000000 (Not Reachable)
  order    : 300000

DNS configuration (for scoped queries)

resolver #1
  nameserver[0] : 192.168.64.1
  if_index : 7 (en0)
  flags    : Scoped, Request A records
  reach    : 0x00020002 (Reachable,Directly Reachable Address)

resolver #2
  nameserver[0] : 10.9.9.9
  if_index : 12 (en5)
  flags    : Scoped, Request A records
  reach    : 0x00000002 (Reachable)
`

func TestOf(t *testing.T) {
	for card, want := range map[int]string{7: "[192.168.64.1]", 12: "[10.9.9.9]", 3: "[]"} {
		if g := fmt.Sprint(of(said, card)); g != want {
			t.Error(card, g, "not", want)
		}
	}
	short, _, _ := strings.Cut(said, "DNS configuration (for")
	if g := fmt.Sprint(of(short, 7)); g != "[192.168.64.1 fe80::1%en0]" {
		t.Error("without a part for scoped queries:", g)
	}
	if len(of("", 7)) != 0 || len(of("No DNS configuration available", 7)) != 0 {
		t.Error("something out of nothing")
	}
}
