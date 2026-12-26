// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package native

import (
	"strings"
	"testing"
)

func TestWords(t *testing.T) {
	if len(table.Langs) != 8 {
		t.Fatal(table.Langs)
	}
	for k, row := range table.Words {
		if len(row) != 8 {
			t.Fatal(k, row)
		}
		for _, l := range table.Langs {
			if s := Words(l).Say(k, "FR"); s == "" || s == k || strings.Contains(s, "{") && k != "co.load" {
				t.Errorf("%s %s: %q", k, l, s)
			}
		}
	}
	for want, langs := range map[string][]string{"pt": {"pt-BR"}, "ht": {"ht-HT", "fr"}, "de": {"DE-ch"}, "en": {"zz", ""}, "fr": {"ja", "fr-CA", "en"}} {
		if got := Words(langs...).Lang; got != want {
			t.Error(langs, got)
		}
	}
	if s := Words("fr").Say("tray.is.on", "US"); s != "Iter est activé\u00a0: États-Unis" {
		t.Errorf("%q", s)
	}
	if IsCountry("ZZ") || !IsCountry("HT") {
		t.Error("countries")
	}
	// every line the programs say is there
	for _, k := range []string{"tray.open", "tray.connect", "tray.off", "tray.quit", "tray.is.off", "tray.is.on", "tray.is.lost", "tray.stays", "st.opening", "st.closing", "st.lost", "st.lost.p", "key.stop", "key.again", "key.unblock", "win.service", "win.webview", "file.kind", "co.load"} {
		if len(table.Words[k]) == 0 {
			t.Error("no words for", k)
		}
	}
}
