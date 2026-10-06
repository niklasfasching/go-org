package org

import (
	"strings"
	"testing"
)

// TestUrlEncodeHref pins ox-html URI normalization of final link
// hrefs: ox-html rebuilds http(s) hrefs through url-encode-url, which
// hexifies path/query/fragment bytes outside its allowed sets
// (UPPER hex) and passes URLs it cannot structure through unchanged.
// go-org historically only HTML-escaped, emitting raw spaces (an
// invalid URI per RFC 3986 section 2.1).
//
// Ground truths captured from Emacs 30.1 / Org 9.7.11 (site website
// backend, 2026-10-06), identical inputs through the forked Hugo
// throwaway on the go-org side:
//
//	[[sp:a b][d]]  (sp -> https://example.org/s/)
//	  -> <a href="https://example.org/s/a%20b">d</a>
//	[[ll:a b][d]]  (ll -> https://example.org, no post-host slash)
//	  -> <a href="https://example.orga b">d</a>  (passthrough, both sides)
//	[[https://example.org/s/a b][d]]  (direct, no abbrev)
//	  -> <a href="https://example.org/s/a%20b">d</a>
//	[[h:a b][d]]  (h -> https://example.org/q=%h)
//	  -> <a href="https://example.org/q=a+b">d</a>  (%h substitution
//	     itself untouched by design; see the %h record in AGENTS.md)
func TestUrlEncodeHref(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			"append space with slash encodes",
			"#+LINK: sp https://example.org/s/\n\nA [[sp:a b][d]].\n",
			`<a href="https://example.org/s/a%20b">d</a>`,
		},
		{
			"append space without slash passes through",
			"#+LINK: ll https://example.org\n\nA [[ll:a b][d]].\n",
			`<a href="https://example.orga b">d</a>`,
		},
		{
			"direct link space with slash encodes",
			"A [[https://example.org/s/a b][d]].\n",
			`<a href="https://example.org/s/a%20b">d</a>`,
		},
		{
			"percent-s space with slash encodes",
			"#+LINK: s https://example.org/s/%s/x\n\nA [[s:a b][d]].\n",
			`<a href="https://example.org/s/a%20b/x">d</a>`,
		},
		{
			"percent-s space without slash passes through",
			"#+LINK: ns https://example.org%s\n\nA [[ns:a b][d]].\n",
			`<a href="https://example.orga b">d</a>`,
		},
		{
			"query space encodes",
			"#+LINK: q https://example.org/?q=\n\nA [[q:a b][d]].\n",
			`<a href="https://example.org/?q=a%20b">d</a>`,
		},
		{
			"paren in path stays raw",
			"#+LINK: sp https://example.org/s/\n\nA [[sp:a(b)][d]].\n",
			`<a href="https://example.org/s/a(b)">d</a>`,
		},
		{
			"plus in fragment stays raw",
			"#+LINK: f https://example.org/p#\n\nA [[f:a+b][d]].\n",
			`<a href="https://example.org/p#a+b">d</a>`,
		},
		{
			"unicode tag hexifies upper",
			"#+LINK: sp https://example.org/s/\n\nA [[sp:caf\xc3\xa9][d]].\n",
			`<a href="https://example.org/s/caf%C3%A9">d</a>`,
		},
		{
			"bare percent passes through",
			"#+LINK: sp https://example.org/s/\n\nA [[sp:100%][d]].\n",
			`<a href="https://example.org/s/100%">d</a>`,
		},
		{
			"nodesc space encodes href and text",
			"#+LINK: sp https://example.org/s/\n\nA [[sp:a b]].\n",
			`<a href="https://example.org/s/a%20b">https://example.org/s/a%20b</a>`,
		},
		{
			"percent-h substitution untouched",
			"#+LINK: h https://example.org/q=%h\n\nA [[h:a b][d]].\n",
			`<a href="https://example.org/q=a+b">d</a>`,
		},
		{
			"plus in path stays raw",
			"#+LINK: sp https://example.org/s/\n\nA [[sp:a+b][d]].\n",
			`<a href="https://example.org/s/a+b">d</a>`,
		},
		{
			"file links untouched",
			"A [[file:/tmp/a b][d]].\n",
			`<a href="/tmp/a b">d</a>`,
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
