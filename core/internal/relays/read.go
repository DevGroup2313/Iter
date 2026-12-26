// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package relays

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"
)

// Read asks Mullvad for its public list of servers. Nothing about the person or this computer goes with the question.
func Read() (List, error) {
	ctx, done := context.WithTimeout(context.Background(), 25*time.Second)
	defer done()
	q, err := http.NewRequestWithContext(ctx, http.MethodGet, Address, nil)
	if err != nil {
		return List{}, err
	}
	q.Header.Set("User-Agent", "Iter")
	a, err := (&http.Client{Transport: &http.Transport{DisableKeepAlives: true}}).Do(q)
	if err != nil {
		return List{}, err
	}
	defer a.Body.Close()
	if a.StatusCode != http.StatusOK {
		return List{}, errors.New(a.Status)
	}
	raw, err := io.ReadAll(io.LimitReader(a.Body, 8<<20))
	if err != nil {
		return List{}, err
	}
	return Published(raw, time.Now().Format("2006-01-02"))
}
