// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package world

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// First is the port of the first made-up server; the second has the one after it.
var First = 51820

// Keys makes the keys of two made-up servers at one address, and writes into a folder what a person would load (FR.conf, US.conf, and
// DE.conf, whose server does not know its key and never answers) and what Run is to be given (peer.txt).
func Keys(dir, server string) error {
	key := func() ([]byte, []byte) {
		k, err := ecdh.X25519().GenerateKey(rand.Reader)
		if err != nil {
			panic(err)
		}
		return k.Bytes(), k.PublicKey().Bytes()
	}
	b64 := base64.StdEncoding.EncodeToString
	mine, minePub := key()
	peers, files := "", map[string]string{}
	for i, c := range []string{"FR", "US"} {
		k, pub := key()
		peers += fmt.Sprintf("%d %s %s ", First+i, hex.EncodeToString(k), hex.EncodeToString(minePub))
		files[c+".conf"] = "[Interface]\nPrivateKey = " + b64(mine) + "\nAddress = 10.99.0.2/32, fd99::2/128\nDNS = 10.99.0.1\n\n[Peer]\nPublicKey = " + b64(pub) + "\nAllowedIPs = 0.0.0.0/0, ::/0\nEndpoint = " + server + ":" + strconv.Itoa(First+i) + "\n"
	}
	_, nobody := key()
	files["DE.conf"] = "[Interface]\nPrivateKey = " + b64(mine) + "\nAddress = 10.99.0.2/32\nDNS = 10.99.0.1\n[Peer]\nPublicKey = " + b64(nobody) + "\nEndpoint = " + server + ":" + strconv.Itoa(First) + "\n"
	files["peer.txt"] = strings.TrimSpace(peers)
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			return err
		}
	}
	return nil
}
