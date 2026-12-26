// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package keep is all Iter keeps: the settings the tunnel needs, the last country and when it connected, the names of the person's own
// networks, and the WireGuard files, sealed by the device (or held in memory only, if the person chose that). Nothing else is written:
// no log of connections and no list of sites.
package keep

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"time"

	"iter/internal/relays"
	"iter/internal/wgfile"
)

// ErrNotNow is a Sealer's word for a key store that does not answer at the moment: the file is left where it is, for another time. Any
// other error means that the file can never be opened again (it was sealed by another device, or the key store was emptied).
var ErrNotNow = errors.New("the key store does not answer")

// Sealer closes and opens a file's text with the device's own key store.
type Sealer interface {
	Seal(text []byte, name string) ([]byte, error)
	Open(sealed []byte, name string) ([]byte, error)
}

// Last is the last country, and when it connected.
type Last struct {
	Country string    `json:"country"`
	Company string    `json:"company"`
	At      time.Time `json:"at"`
}

// Entry names a file without showing it.
type Entry struct {
	ID      string `json:"id"`
	Company string `json:"company"`
	Country string `json:"country"`
}

type settings struct {
	When  string   `json:"when"`
	Own   []string `json:"own"`
	Loose bool     `json:"loose"` // files are held in memory only
	Last  *Last    `json:"last,omitempty"`
	Files []Entry  `json:"files"`
}

// Keep is the store.
type Keep struct {
	dir    string
	sealer Sealer
	s      settings
	files  map[string]wgfile.File
	list   relays.List
}

// Open reads the store from its folder, which must already exist and be closed to other people of this computer.
func Open(dir string, sealer Sealer) *Keep {
	k := &Keep{dir: dir, sealer: sealer, files: map[string]wgfile.File{}, list: relays.Carried()}
	if b, err := os.ReadFile(k.path("iter.json")); err == nil {
		_ = json.Unmarshal(b, &k.s)
	}
	if k.s.When != "signin" && k.s.When != "wifi" {
		k.s.When = "press"
	}
	var there []Entry
	for _, e := range k.s.Files { // a file that can no longer be opened is not there
		f, err := k.unseal(e.ID)
		switch {
		case err == nil:
			k.files[e.ID] = f
			there = append(there, e)
		case errors.Is(err, ErrNotNow):
			there = append(there, e)
		default:
			_ = os.Remove(k.path(e.ID + ".sealed"))
		}
	}
	k.s.Files = there
	if b, err := os.ReadFile(k.path("servers.json")); err == nil {
		if l, err := relays.Kept(b); err == nil && l.Date > k.list.Date {
			k.list = l
		}
	}
	return k
}

func (k *Keep) path(name string) string { return filepath.Join(k.dir, name) }

// write replaces a file whole, or not at all.
func (k *Keep) write(name string, b []byte) error {
	f, err := os.CreateTemp(k.dir, "new-*")
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	err = errors.Join(err, f.Sync(), f.Close())
	if err == nil {
		err = os.Rename(f.Name(), k.path(name))
	}
	if err != nil {
		_ = os.Remove(f.Name())
	}
	return err
}

func (k *Keep) save() error {
	s := k.s
	if s.Loose {
		s.Files = nil
	}
	b, _ := json.Marshal(s)
	return k.write("iter.json", b)
}

func (k *Keep) seal(id string) error {
	b, err := k.sealer.Seal([]byte(k.files[id].Text()), id)
	if err != nil {
		return err
	}
	return k.write(id+".sealed", b)
}

func (k *Keep) unseal(id string) (wgfile.File, error) {
	b, err := os.ReadFile(k.path(filepath.Base(id) + ".sealed"))
	if err != nil {
		return wgfile.File{}, err
	}
	if b, err = k.sealer.Open(b, id); err != nil {
		return wgfile.File{}, err
	}
	return wgfile.Read(b)
}

// Files names every file kept.
func (k *Keep) Files() []Entry { return append([]Entry{}, k.s.Files...) }

// File finds the file that reaches a country with a company: Mullvad's one file reaches all of its countries.
func (k *Keep) File(company, country string) (wgfile.File, bool) {
	for _, e := range k.s.Files {
		if e.Company == company && (company == "mullvad" || e.Country == country) {
			f, ok := k.files[e.ID]
			if !ok { // the key store did not answer when Iter started
				if again, err := k.unseal(e.ID); err == nil {
					f, ok, k.files[e.ID] = again, true, again
				}
			}
			return f, ok
		}
	}
	return wgfile.File{}, false
}

// Add keeps a file in the place of the one that did the same work before.
func (k *Keep) Add(company, country string, f wgfile.File) error {
	if company == "mullvad" {
		country = ""
	}
	var b [8]byte
	_, _ = rand.Read(b[:])
	e := Entry{ID: hex.EncodeToString(b[:]), Company: company, Country: country}
	k.files[e.ID] = f
	if !k.s.Loose {
		if err := k.seal(e.ID); err != nil {
			delete(k.files, e.ID)
			return err
		}
	}
	for _, old := range k.Files() {
		if old.Company == company && old.Country == country {
			k.drop(old.ID)
		}
	}
	k.s.Files = append(k.s.Files, e)
	sort.SliceStable(k.s.Files, func(i, j int) bool { return k.s.Files[i].Company < k.s.Files[j].Company })
	return k.save()
}

func (k *Keep) drop(id string) bool {
	for i, e := range k.s.Files {
		if e.ID == id {
			k.s.Files = append(k.s.Files[:i:i], k.s.Files[i+1:]...)
			delete(k.files, id)
			_ = os.Remove(k.path(id + ".sealed"))
			return true
		}
	}
	return false
}

// Remove forgets a file and its key.
func (k *Keep) Remove(id string) bool {
	if !k.drop(id) {
		return false
	}
	_ = k.save()
	return true
}

// Sealed says whether files are kept from one start to the next.
func (k *Keep) Sealed() bool { return !k.s.Loose }

// SetSealed keeps the files on the device, or takes them off it and holds them in memory only.
func (k *Keep) SetSealed(on bool) error {
	if on == !k.s.Loose {
		return nil
	}
	for _, e := range k.s.Files { // every one of them must be in memory before any is taken off the device
		if _, ok := k.File(e.Company, e.Country); !ok {
			return ErrNotNow
		}
	}
	for _, e := range k.s.Files {
		if on {
			if err := k.seal(e.ID); err != nil {
				return err
			}
		} else {
			_ = os.Remove(k.path(e.ID + ".sealed"))
		}
	}
	k.s.Loose = !on
	return k.save()
}

// Leave is called when Iter closes: files held in memory only are forgotten.
func (k *Keep) Leave() {
	if k.s.Loose {
		k.s.Files, k.files = nil, map[string]wgfile.File{}
	}
}

// When says when Iter connects: "press", "signin" or "wifi".
func (k *Keep) When() string { return k.s.When }

// SetWhen changes it.
func (k *Keep) SetWhen(w string) error { k.s.When = w; return k.save() }

// Own names the person's own networks.
func (k *Keep) Own() []string { return append([]string{}, k.s.Own...) }

// IsOwn says whether a network is one of them.
func (k *Keep) IsOwn(name string) bool {
	for _, n := range k.s.Own {
		if n == name {
			return true
		}
	}
	return false
}

// SetOwn marks a network as the person's own, or no longer.
func (k *Keep) SetOwn(name string, own bool) error {
	var out []string
	for _, n := range k.s.Own {
		if n != name {
			out = append(out, n)
		}
	}
	if own && name != "" {
		out = append(out, name)
	}
	k.s.Own = out
	return k.save()
}

// Last is the last country, if it was not forgotten.
func (k *Keep) Last() (Last, bool) {
	if k.s.Last == nil {
		return Last{}, false
	}
	return *k.s.Last, true
}

// SetLast keeps the last country and the time.
func (k *Keep) SetLast(l Last) error { k.s.Last = &l; return k.save() }

// Forget clears them.
func (k *Keep) Forget() error { k.s.Last = nil; return k.save() }

// Servers is Mullvad's list.
func (k *Keep) Servers() relays.List { return k.list }

// SetServers keeps a newer list.
func (k *Keep) SetServers(l relays.List) error { k.list = l; return k.write("servers.json", l.Bytes()) }
