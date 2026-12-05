package org

import (
	"strings"
	"testing"
)

// TestLinkAbbrevExpansion pins plain-append link abbreviation: a
// #+LINK: keyword defines a protocol prefix, and [[proto:tag][desc]]
// renders desc linked to prefix+tag with no separator inserted.
//
// Ground truth captured from Emacs 30.1 / Org 9.7.11 (site website
// backend, 2026-10-05):
//
//	#+LINK: ll https://example.org
//	[[ll:page][plain]]  -> <a href="https://example.orgpage">plain</a>
//	[[ll:other]]        -> <a href="https://example.orgother">https://example.orgother</a>
func TestLinkAbbrevExpansion(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			"abbrev with description appends tag",
			"#+LINK: ll https://example.org\n\nPlain [[ll:page][plain]].\n",
			`<a href="https://example.orgpage">plain</a>`,
		},
		{
			"abbrev without description appends tag",
			"#+LINK: ll https://example.org\n\nBare [[ll:other]] here.\n",
			`<a href="https://example.orgother">https://example.orgother</a>`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := New().Silent()
			out, err := cfg.Parse(strings.NewReader(tc.in), "t.org").Write(NewHTMLWriter())
			if err != nil {
				t.Fatalf("Write error: %s", err)
			}
			if !strings.Contains(out, tc.want) {
				t.Errorf("output missing %q, got:\n%s", tc.want, out)
			}
		})
	}
}
