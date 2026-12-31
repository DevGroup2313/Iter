// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package seal is the Mac's own key store, for Iter's files: each file is sealed (AES-256-GCM, its name bound in) with one key of Iter's,
// kept in a file of Iter's own folder that only the Mac's administrator reads (the folder 0700 and the file 0600, both the
// administrator's).
//
// The key was first kept in the Mac's System keychain. The trials on GitHub's Macs (28 December 2026) found that a program run by a
// person who is not the administrator could read it there: the keychain gives an item to the program that made it, and that program
// (the Mac's own security tool) is anyone's to run. So the key is kept where the Mac's own file rights hold it, and a key found in the
// keychain is moved out of it.
package seal

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"iter/internal/keep"
)

const (
	keychain = "/Library/Keychains/System.keychain"
	service  = "app.iter.tunnel"
	account  = "seal"
)

// Seal seals and opens Iter's files.
type Seal struct {
	Dir string // Iter's own folder

	once sync.Once
	key  []byte
	err  error
}

// File is where the key is kept.
func (s *Seal) File() string { return filepath.Join(s.Dir, "seal.key") }

// Ready says whether the key is there to seal and open with, and why not.
func (s *Seal) Ready() error { s.once.Do(s.load); return s.err }

// fromKeychain reads a key an earlier Iter kept in the keychain, if there is one.
func fromKeychain() []byte {
	out, err := exec.Command("/usr/bin/security", "find-generic-password", "-a", account, "-s", service, "-w", keychain).Output()
	if err != nil {
		return nil
	}
	k, err := hex.DecodeString(strings.TrimSpace(string(out)))
	if err != nil || len(k) != 32 {
		return nil
	}
	return k
}

func dropKeychain() {
	_ = exec.Command("/usr/bin/security", "delete-generic-password", "-a", account, "-s", service, keychain).Run()
}

// put writes the key, whole or not at all, readable by the administrator alone.
func (s *Seal) put(k []byte) error {
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return err
	}
	_ = os.Chmod(s.Dir, 0o700)
	tmp := s.File() + ".new"
	_ = os.Remove(tmp)
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(k); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, s.File())
}

func (s *Seal) load() {
	b, err := os.ReadFile(s.File())
	if err != nil && !errors.Is(err, os.ErrNotExist) { // it is there, and cannot be read at this moment
		s.err = keep.ErrNotNow
		return
	}
	if err == nil {
		if len(b) != 32 {
			s.err = errors.New("Iter's key is damaged: " + s.File())
			return
		}
		_ = os.Chmod(s.File(), 0o600)
		_ = os.Chmod(s.Dir, 0o700)
		s.key = b
		dropKeychain() // a copy an earlier Iter left in the keychain goes
		return
	}
	k := fromKeychain() // the key of an earlier Iter, which kept it in the keychain, so its sealed files still open
	if k == nil {
		k = make([]byte, 32)
		if _, err := rand.Read(k); err != nil {
			s.err = err
			return
		}
	}
	if err := s.put(k); err != nil {
		s.err = err
		return
	}
	dropKeychain()
	s.key = k
}

func (s *Seal) aead() (cipher.AEAD, error) {
	s.once.Do(s.load)
	if s.err != nil {
		return nil, s.err
	}
	b, err := aes.NewCipher(s.key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(b)
}

// Seal seals a file's words, its name bound in.
func (s *Seal) Seal(text []byte, name string) ([]byte, error) {
	g, err := s.aead()
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, g.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return g.Seal(nonce, nonce, text, []byte(name)), nil
}

// Open opens what Seal sealed under the same name.
func (s *Seal) Open(sealed []byte, name string) ([]byte, error) {
	g, err := s.aead()
	if err != nil {
		return nil, err
	}
	if len(sealed) < g.NonceSize() {
		return nil, errors.New("not sealed by Iter")
	}
	return g.Open(nil, sealed[:g.NonceSize()], sealed[g.NonceSize():], []byte(name))
}
