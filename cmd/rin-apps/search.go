package main

import (
	"sort"
	"strings"
	"unicode"
)

type app struct{ Name, Version, Publisher, Scope, Code string }

func fold(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, text)
}

// Match names first, then publishers, abbreviations and small spelling errors.
func score(a app, q string) int {
	name := strings.ToLower(a.Name)
	if name == q {
		return 0
	}
	n, f := fold(name), fold(q)
	if strings.Contains(name, q) {
		return 1
	}
	if f == "" {
		return -1
	}
	if strings.Contains(n, f) {
		return 2
	}
	if strings.Contains(fold(a.Publisher), f) {
		return 3
	}
	want := []rune(f)
	if len(want) < 2 {
		return -1
	}
	i := 0
	for _, c := range n {
		if c == want[i] {
			i++
			if i == len(want) {
				return 4
			}
		}
	}
	if len(want) < 3 || len(want) > 80 {
		return -1
	}
	for _, word := range append(strings.Fields(name), n) {
		r := []rune(fold(word))
		if len(r) >= len(want)-2 && len(r) <= len(want)+2 && distance(want, r) <= min(2, max(1, len(want)/4)) {
			return 5
		}
	}
	return -1
}

func distance(a, b []rune) int {
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i, x := range a {
		diag := row[0]
		row[0] = i + 1
		for j, y := range b {
			cost := 0
			if x != y {
				cost = 1
			}
			old := row[j+1]
			row[j+1] = min(row[j]+1, old+1, diag+cost)
			diag = old
		}
	}
	return row[len(b)]
}

func search(all []app, query string) []app {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil
	}
	type hit struct {
		item app
		rank int
	}
	var found []hit
	for _, a := range all {
		if s := score(a, q); s >= 0 {
			found = append(found, hit{a, s})
		}
	}
	sort.SliceStable(found, func(i, j int) bool {
		if found[i].rank != found[j].rank {
			return found[i].rank < found[j].rank
		}
		return found[i].item.Name < found[j].item.Name
	})
	out := make([]app, len(found))
	for i, h := range found {
		out[i] = h.item
	}
	return out
}
