// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package firewall

import "testing"

// The one Windows publishes for its own installer.
func TestServiceSID(t *testing.T) {
	if s, _ := serviceSID("TrustedInstaller"); s != "S-1-5-80-956008885-3418522649-1831038044-1853292631-2271478464" {
		t.Fatal(s)
	}
}
