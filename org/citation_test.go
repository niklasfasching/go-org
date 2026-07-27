package org

import (
	"strings"
	"testing"
)

// TestCitationParse verifies the parser recognizes the citation shapes
// used by Emacs Org 9.7.11. Each row here maps to a specific
// ert-deftest in testing/lisp/test-oc.el at the referenced line.
func TestCitationParse(t *testing.T) {
	cases := []struct {
		name         string
		in           string
		style        string
		keys         []string
		perRefPrefix []string
		perRefSuffix []string
		globalPrefix string
		globalSuffix string
	}{
		{
			// test-oc.el:156-165: "[cite:@a]" -> one ref, key "a".
			name: "simple",
			in:   "[cite:@a]",
			keys: []string{"a"},
		},
		{
			// test-oc.el:167-171: "[cite:@a;@b]" preserves order.
			name: "multi",
			in:   "[cite:@a;@b]",
			keys: []string{"a", "b"},
		},
		{
			// test-oc.el:172-187: per-ref prefix + suffix.
			name:         "per-ref-prefix-suffix",
			in:           "[cite:prefix @a suffix;@b]",
			keys:         []string{"a", "b"},
			perRefPrefix: []string{"prefix ", ""},
			perRefSuffix: []string{" suffix", ""},
		},
		{
			// test-oc.el:188-193: global prefix + global suffix.
			name:         "global-affixes",
			in:           "[cite:common prefix; @a ; common suffix]",
			keys:         []string{"a"},
			perRefPrefix: []string{" "},
			perRefSuffix: []string{" "},
			globalPrefix: "common prefix",
			globalSuffix: " common suffix",
		},
		{
			// [citet:@k] is the shorthand for [cite/t:@k]; the alias
			// is honored by oc-basic and other Org processors as a
			// legacy form.
			name:  "citet-alias",
			in:    "[citet:@Knuth1997]",
			style: "t",
			keys:  []string{"Knuth1997"},
		},
		{
			// Explicit style. test-oc.el:294-309.
			name:  "explicit-style",
			in:    "[cite/a:@a]",
			style: "a",
			keys:  []string{"a"},
		},
	}
	d := New().Silent().Parse(strings.NewReader(""), "test")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			n, node := d.parseCitation(tc.in, 0)
			if n == 0 {
				t.Fatalf("parseCitation returned 0 for %q", tc.in)
			}
			c, ok := node.(Citation)
			if !ok {
				t.Fatalf("parseCitation returned %T, want Citation", node)
			}
			if c.Style != tc.style {
				t.Errorf("style=%q, want %q", c.Style, tc.style)
			}
			if len(c.Refs) != len(tc.keys) {
				t.Fatalf("got %d refs, want %d (%+v)", len(c.Refs), len(tc.keys), c.Refs)
			}
			for i, want := range tc.keys {
				if c.Refs[i].Key != want {
					t.Errorf("ref[%d].Key=%q, want %q", i, c.Refs[i].Key, want)
				}
			}
			if tc.perRefPrefix != nil {
				for i, want := range tc.perRefPrefix {
					if c.Refs[i].Prefix != want {
						t.Errorf("ref[%d].Prefix=%q, want %q", i, c.Refs[i].Prefix, want)
					}
				}
			}
			if tc.perRefSuffix != nil {
				for i, want := range tc.perRefSuffix {
					if c.Refs[i].Suffix != want {
						t.Errorf("ref[%d].Suffix=%q, want %q", i, c.Refs[i].Suffix, want)
					}
				}
			}
			if c.GlobalPrefix != tc.globalPrefix {
				t.Errorf("GlobalPrefix=%q, want %q", c.GlobalPrefix, tc.globalPrefix)
			}
			if c.GlobalSuffix != tc.globalSuffix {
				t.Errorf("GlobalSuffix=%q, want %q", c.GlobalSuffix, tc.globalSuffix)
			}
		})
	}
}

// TestCitationHTMLFallback: with no ResolveCite installed, the HTML
// writer should emit the literal Org-source form (escaped). This
// documents the graceful-degradation behavior and guards against
// silent citation loss.
func TestCitationHTMLFallback(t *testing.T) {
	src := "Text [cite:@k] end.\n"
	got, err := New().Silent().Parse(strings.NewReader(src), "t").Write(NewHTMLWriter())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "[cite:@k]") {
		t.Errorf("expected literal [cite:@k] in HTML fallback; got:\n%s", got)
	}
}

// TestCitationResolveCite: a registered ResolveCite handler replaces
// the citation with whatever Node it returns (here, a RegularLink
// pointing at the bibliography anchor). This is the surface
// downstream consumers use to render citations.
func TestCitationResolveCite(t *testing.T) {
	c := New().Silent()
	c.ResolveCite = func(cit Citation) Node {
		if len(cit.Refs) == 0 {
			return nil
		}
		key := cit.Refs[0].Key
		return RegularLink{
			Protocol:    "",
			Description: []Node{Text{Content: "Author, 1997"}},
			URL:         "#" + key,
		}
	}
	src := "Text [cite:@Knuth1997] end.\n"
	got, err := c.Parse(strings.NewReader(src), "t").Write(NewHTMLWriter())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `href="#Knuth1997"`) {
		t.Errorf("expected resolved link href in HTML; got:\n%s", got)
	}
	if !strings.Contains(got, "Author, 1997") {
		t.Errorf("expected resolved link description in HTML; got:\n%s", got)
	}
	if strings.Contains(got, "[cite:@Knuth1997]") {
		t.Errorf("literal cite text leaked through despite ResolveCite: \n%s", got)
	}
}
