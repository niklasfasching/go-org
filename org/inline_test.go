package org

import (
	"strings"
	"testing"
)

// TestMultiLineLinkTarget locks go-org to Emacs Org's handling of a
// bracket link whose target spans a line break. Emacs's org-element
// parses [[a\n  b]] with path "a b": each maximal whitespace run that
// contains a newline collapses to a single space, while newline-free
// whitespace runs are preserved. go-org historically bailed out of
// parseRegularLink on any newline in the link, leaking the literal
// "[[...]]" markup into the output.
//
// Ground truth captured from Emacs 30.1 / Org 9.7.11:
//
//	[[note:A note that spans\ntwo lines here]]
//	  -> path "note:A note that spans two lines here"
//	[[note:one two\n    three   four]]
//	  -> path "note:one two three   four"   (interior "   " kept)
func TestMultiLineLinkTarget(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string // the link/target string passed to ResolveLink
	}{
		{
			"newline plus indent collapses to single space",
			"a [[note:A note that spans\ntwo lines here]] b\n",
			"note:A note that spans two lines here",
		},
		{
			"newline-free space runs preserved",
			"a [[note:one two\n    three   four]] b\n",
			"note:one two three   four",
		},
		{
			"trailing spaces before newline collapse with it",
			"a [[note:foo   \n   bar]] b\n",
			"note:foo bar",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got string
			cfg := New().Silent()
			cfg.ResolveLink = func(protocol string, description []Node, link string) Node {
				got = link
				return Text{Content: "<x>"}
			}
			if _, err := cfg.Parse(strings.NewReader(tc.in), "t.org").Write(NewHTMLWriter()); err != nil {
				t.Fatalf("Write error: %s", err)
			}
			if got != tc.want {
				t.Errorf("link target = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestMultiLineLinkDescriptionUntouched confirms only the target is
// newline-collapsed; a multi-line DESCRIPTION keeps its newline (Emacs
// renders the description verbatim, preserving the line break).
func TestMultiLineLinkDescriptionUntouched(t *testing.T) {
	var gotLink string
	cfg := New().Silent()
	cfg.ResolveLink = func(protocol string, description []Node, link string) Node {
		gotLink = link
		return RegularLink{Protocol: protocol, Description: description, URL: link}
	}
	// Single-line target, multi-line description.
	in := "a [[fignote:x.png][This, e.g., adds a\nmulti line caption]] b\n"
	out, err := cfg.Parse(strings.NewReader(in), "t.org").Write(NewHTMLWriter())
	if err != nil {
		t.Fatalf("Write error: %s", err)
	}
	if gotLink != "fignote:x.png" {
		t.Errorf("link = %q, want %q", gotLink, "fignote:x.png")
	}
	// The description's newline must survive in the rendered output.
	if !strings.Contains(out, "adds a\nmulti line caption") {
		t.Errorf("description newline not preserved in output:\n%s", out)
	}
}
