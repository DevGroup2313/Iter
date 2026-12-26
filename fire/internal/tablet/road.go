// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

package tablet

import (
	"encoding/json"
	"errors"
	"sync"
	"time"
)

// road carries what is said to Android, in order. Nobody waits for it to be heard.
type road struct {
	mu   sync.Mutex
	more *sync.Cond
	list [][]byte
}

func newRoad() *road {
	r := &road{}
	r.more = sync.NewCond(&r.mu)
	return r
}

func (r *road) put(x any) {
	b, err := json.Marshal(x)
	if err != nil {
		return
	}
	r.mu.Lock()
	r.list = append(r.list, b)
	r.mu.Unlock()
	r.more.Signal()
}

// take waits for the next thing.
func (r *road) take() []byte {
	r.mu.Lock()
	defer r.mu.Unlock()
	for len(r.list) == 0 {
		r.more.Wait()
	}
	b := r.list[0]
	r.list = r.list[1:]
	return b
}

// answer is what Android says to something it was asked for.
type answer struct {
	N    int      `json:"n"`
	Err  string   `json:"err"`
	List []string `json:"list"`
	Data []byte   `json:"data"`
	Fd   int      `json:"fd"`
}

var errNoAnswer = errors.New("android does not answer")

type asks struct {
	mu   sync.Mutex
	n    int
	wait map[int]chan answer
}

// ask asks Android for something and waits for the answer. late is given an answer that comes after all patience has gone.
func (t *Tablet) ask(patience time.Duration, late func(answer), what string, more map[string]any) (answer, error) {
	c := make(chan answer, 1)
	t.asks.mu.Lock()
	t.asks.n++
	n := t.asks.n
	t.asks.wait[n] = c
	t.asks.mu.Unlock()
	m := map[string]any{"t": what, "n": n}
	for k, v := range more {
		m[k] = v
	}
	t.road.put(m)
	gone := time.NewTimer(patience)
	defer gone.Stop()
	select {
	case a := <-c:
		if a.Err != "" {
			return a, errors.New(a.Err)
		}
		return a, nil
	case <-gone.C:
		go func() {
			if a := <-c; late != nil {
				late(a)
			}
		}()
		return answer{}, errNoAnswer
	}
}

func (t *Tablet) answered(a answer) {
	t.asks.mu.Lock()
	c := t.asks.wait[a.N]
	delete(t.asks.wait, a.N)
	t.asks.mu.Unlock()
	if c != nil {
		c <- a
	}
}
