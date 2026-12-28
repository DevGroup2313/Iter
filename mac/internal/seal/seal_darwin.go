// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package seal is the Mac's own key store, for Iter's files: each file is sealed (AES-256-GCM, its name bound in) with one key of Iter's,
// and that key is kept in the Mac's System keychain, which only the administrator reaches. Iter's helper speaks with the keychain through
// the Mac's own tool, given its words on its input, so that the key never stands on a command line. Where the keychain does not answer,
// the key is kept in a file of Iter's own folder, which only the administrator reads.
package seal

import (
	"bytes"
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
	in   bool // the key is in the keychain
	err  error
}

func (s *Seal) file() string { return filepath.Join(s.Dir, "seal.key") }

// InKeychain says whether the key is kept in the Mac's keychain (else in Iter's folder).
func (s *Seal) InKeychain() bool { s.once.Do(s.load); return s.in }

func fromKeychain() ([]byte, error) {
	out, err := exec.Command("/usr/bin/security", "find-generic-password", "-a", account, "-s", service, "-w", keychain).Output()
	if err != nil {
		return nil, err
	}
	k, err := hex.DecodeString(strings.TrimSpace(string(out)))
	if err != nil || len(k) != 32 {
		return nil, errors.New("not Iter's key")
	}
	return k, nil
}

func toKeychain(k []byte) error {
	c := exec.Command("/usr/bin/security", "-i")
	c.Stdin = strings.NewReader("add-generic-password -U -a " + account + " -s " + service + " -l Iter -w " + hex.EncodeToString(k) + " " + keychain + "\n")
	var out bytes.Buffer
	c.Stdout, c.Stderr = &out, &out
	if err := c.Run(); err != nil {
		return err
	}
	got, err := fromKeychain()
	if err != nil || !bytes.Equal(got, k) {
		return errors.New("the keychain did not keep the key")
	}
	return nil
}

func (s *Seal) load() {
	if k, err := fromKeychain(); err == nil {
		s.key, s.in = k, true
		return
	}
	if b, err := os.ReadFile(s.file()); err == nil && len(b) == 32 {
		s.key = b
		if toKeychain(b) == nil { // a key kept in the folder before the keychain answered goes into it
			s.in = true
			_ = os.Remove(s.file())
		}
		return
	}
	k := make([]byte, 32)
	if _, err := rand.Read(k); err != nil {
		s.err = err
		return
	}
	if toKeychain(k) == nil {
		s.key, s.in = k, true
		return
	}
	if err := os.WriteFile(s.file(), k, 0o600); err != nil {
		s.err = err
		return
	}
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
