// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package keep

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"iter/internal/wgfile"
)

type turn struct{} // a seal for the tests: each byte turned round, with the name in front

func (turn) Seal(t []byte, name string) ([]byte, error) {
	out := []byte(name + "\x00")
	for _, b := range t {
		out = append(out, ^b)
	}
	return out, nil
}
func (turn) Open(s []byte, name string) ([]byte, error) {
	n, body, ok := bytes.Cut(s, []byte{0})
	if !ok || string(n) != name {
		return nil, errors.New("another name")
	}
	out := make([]byte, len(body))
	for i, b := range body {
		out[i] = ^b
	}
	return out, nil
}

const text = "[Interface]\nPrivateKey = QUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUE=\nAddress = 10.2.0.2/32\nDNS = 10.2.0.1\n[Peer]\nPublicKey = QkJCQkJCQkJCQkJCQkJCQkJCQkJCQkJCQkJCQkJCQkI=\nEndpoint = 198.51.100.7:51820\n"

func disk(t *testing.T, dir string) string {
	t.Helper()
	var all []string
	_ = filepath.Walk(dir, func(p string, i os.FileInfo, _ error) error {
		if !i.IsDir() {
			b, _ := os.ReadFile(p)
			all = append(all, filepath.Base(p)+": "+string(b))
		}
		return nil
	})
	return strings.Join(all, "\n")
}

func TestSealedFilesComeBack(t *testing.T) {
	dir := t.TempDir()
	k := Open(dir, turn{})
	f, err := wgfile.Read([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{"FR", "DE", "FR"} {
		if err := k.Add("proton", c, f); err != nil {
			t.Fatal(err)
		}
	}
	if err := k.Add("mullvad", "FR", f); err != nil {
		t.Fatal(err)
	}
	if n := len(k.Files()); n != 3 {
		t.Fatalf("a newer file for France takes the older one's place, and Mullvad's stands for all: %d", n)
	}
	if d := disk(t, dir); strings.Contains(d, f.PrivateKey) || strings.Contains(d, "PrivateKey") {
		t.Fatal("a key lies open on the disk")
	}
	k = Open(dir, turn{})
	if _, ok := k.File("proton", "FR"); !ok || len(k.Files()) != 3 {
		t.Fatal("the files did not come back")
	}
	if _, ok := k.File("mullvad", "JP"); !ok {
		t.Fatal("Mullvad's file reaches every country")
	}
	if _, ok := k.File("proton", "JP"); ok {
		t.Fatal("Proton's file for France does not reach Japan")
	}
	for _, e := range k.Files() {
		if !k.Remove(e.ID) {
			t.Fatal("a file could not be removed")
		}
	}
	if d := disk(t, dir); strings.Contains(d, ".sealed") {
		t.Fatal("a removed file is still there: " + d)
	}
}

func TestLooseFilesAreNeverWritten(t *testing.T) {
	dir := t.TempDir()
	k := Open(dir, turn{})
	f, _ := wgfile.Read([]byte(text))
	_ = k.Add("own", "HT", f)
	if err := k.SetSealed(false); err != nil {
		t.Fatal(err)
	}
	if d := disk(t, dir); strings.Contains(d, ".sealed") || strings.Contains(d, `"HT"`) {
		t.Fatal("the file is still on the disk: " + d)
	}
	if _, ok := k.File("own", "HT"); !ok {
		t.Fatal("it should still be in memory")
	}
	_ = k.Add("own", "FR", f)
	if d := disk(t, dir); strings.Contains(d, ".sealed") {
		t.Fatal("a new file was written")
	}
	if len(Open(dir, turn{}).Files()) != 0 {
		t.Fatal("nothing should come back at the next start")
	}
	if err := k.SetSealed(true); err != nil || len(Open(dir, turn{}).Files()) != 2 {
		t.Fatal("sealing them again should keep them")
	}
	_ = k.SetSealed(false)
	k.Leave()
	if len(k.Files()) != 0 {
		t.Fatal("closing Iter should forget them")
	}
}

func TestOnlyTheLastCountry(t *testing.T) {
	dir := t.TempDir()
	k := Open(dir, turn{})
	for i, c := range []string{"US", "FR", "ES"} {
		_ = k.SetLast(Last{Country: c, Company: "mullvad", At: time.Date(2026, 12, 20+i, 9, 0, 0, 0, time.UTC)})
	}
	_ = k.SetOwn("Home", true)
	_ = k.SetWhen("wifi")
	d := disk(t, dir)
	if strings.Contains(d, `"US"`) || strings.Contains(d, `"FR"`) || !strings.Contains(d, `"ES"`) {
		t.Fatal("only the last country is kept: " + d)
	}
	k = Open(dir, turn{})
	if l, ok := k.Last(); !ok || l.Country != "ES" || !k.IsOwn("Home") || k.When() != "wifi" {
		t.Fatal("the settings did not come back")
	}
	_ = k.Forget()
	_ = k.SetOwn("Home", false)
	if d := disk(t, dir); strings.Contains(d, `"ES"`) || strings.Contains(d, "Home") {
		t.Fatal("something was not forgotten: " + d)
	}
}

func TestABrokenStoreIsAnEmptyOne(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "iter.json"), []byte(`{"when":"always","files":[{"id":"../../x","company":"own","country":"FR"}`), 0o600)
	if k := Open(dir, turn{}); k.When() != "press" || len(k.Files()) != 0 {
		t.Fatal("a broken store should be read as an empty one")
	}
}

// slow is a key store that does not answer until it is awake.
type slow struct {
	turn
	awake *bool
}

func (s slow) Open(b []byte, name string) ([]byte, error) {
	if !*s.awake {
		return nil, ErrNotNow
	}
	return s.turn.Open(b, name)
}

func TestAKeyStoreThatIsSlowLosesNothing(t *testing.T) {
	dir := t.TempDir()
	f, _ := wgfile.Read([]byte(text))
	if err := Open(dir, turn{}).Add("own", "FR", f); err != nil {
		t.Fatal(err)
	}
	awake := false
	k := Open(dir, slow{awake: &awake})
	if len(k.Files()) != 1 {
		t.Fatal("the file is no longer named")
	}
	if _, ok := k.File("own", "FR"); ok {
		t.Fatal("it cannot have been read")
	}
	if k.SetSealed(false) == nil || !strings.Contains(disk(t, dir), ".sealed") {
		t.Fatal("it was taken off the device before it was in memory")
	}
	awake = true
	if g, ok := k.File("own", "FR"); !ok || g.Text() != f.Text() {
		t.Fatal("it is not read once the key store answers")
	}
	if k.SetSealed(false) != nil || strings.Contains(disk(t, dir), ".sealed") {
		t.Fatal("it is not taken off the device")
	}
}
