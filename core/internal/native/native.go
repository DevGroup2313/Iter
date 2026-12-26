// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// Package native holds the few words the programs say themselves: the menu by the clock, the notices, the list of services. They are
// the page's own words, taken from src/words by build.py.
package native

import (
	_ "embed"
	"encoding/json"
	"strings"
)

//go:embed native.json
var raw []byte

var table = func() (t struct {
	Langs     []string            `json:"langs"`
	Words     map[string][]string `json:"words"`
	Countries map[string][]string `json:"countries"`
}) {
	if err := json.Unmarshal(raw, &t); err != nil {
		panic(err)
	}
	return t
}()

// Book is one language.
type Book struct {
	Lang string
	at   int
}

// Words opens the book of the first of these languages there is one for ("pt-BR" and "pt" are the same book); English, if none.
func Words(langs ...string) Book {
	for _, l := range langs {
		l, _, _ = strings.Cut(strings.ToLower(l), "-")
		for i, x := range table.Langs {
			if x == l {
				return Book{x, i}
			}
		}
	}
	return Book{table.Langs[0], 0}
}

// Say gives a line, with its blank filled in ({country}).
func (b Book) Say(key string, country ...string) string {
	row := table.Words[key]
	if len(row) <= b.at {
		return key
	}
	s := row[b.at]
	if len(country) > 0 {
		s = strings.ReplaceAll(s, "{country}", b.Country(country[0]))
	}
	return s
}

// Country is a country's name.
func (b Book) Country(code string) string {
	if row := table.Countries[code]; len(row) > b.at {
		return row[b.at]
	}
	return code
}

// IsCountry says whether there is such a country.
func IsCountry(code string) bool { return len(table.Countries[code]) > 0 }
