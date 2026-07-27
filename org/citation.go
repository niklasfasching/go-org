package org

import (
	"fmt"
	"regexp"
	"strings"
)

// Citation is a parsed org-cite reference such as [cite:@k], [citet:@k],
// or [cite/style:global prefix; prefix1 @key1 suffix1; global suffix].
//
// Style is the raw style token ("" for the default, "t" for the citet
// shorthand, "a", "ft", "n", "na", "nb", "text", "author",
// "noauthor", "nocite", "numeric", "footnote", "note"). Prefix and
// Suffix on each CitationRef contain per-ref affixes; GlobalPrefix
// and GlobalSuffix contain the affixes that apply to the citation as
// a whole. Emacs Org's "main affixes" behavior, where a single-ref
// citation's local prefix/suffix is promoted to the main prefix/suffix
// which is intentionally deferred to the ResolveCite consumer, so
// downstreams can pick a semantics without go-org baking one in.
type Citation struct {
	Style        string
	Refs         []CitationRef
	GlobalPrefix string
	GlobalSuffix string
}

// CitationRef is a single reference within a Citation. Prefix and
// Suffix are the raw substrings between the segment boundary and the
// @key on either side (i.e. before/after the key, within the segment,
// per Emacs Org semantics; see test-oc.el:172-187 in
// release_9.8.8).
type CitationRef struct {
	Key    string
	Prefix string
	Suffix string
}

// String returns a literal Org-source rendering of the Citation so
// the OrgWriter emits round-trippable text.
func (c Citation) String() string { return String(c) }

// Matches [cite:  or [cite/style:  at start; style captured (may
// contain slashes/underscores/dashes/alnums, per
// org-element-citation-prefix-re in org-mode 9.8.8:
//
//	lisp/org-element.el:117-123).
//
// Also accepts the [citet:...] shorthand as a legacy form aliasing
// [cite/t:...].
var citationPrefixRegexp = regexp.MustCompile(
	`^\[cite(t)?(?:/([\w/_\-]+))?:\s*`)

// Matches @KEY where KEY chars match org-element-citation-key-re
// (lisp/org-element.el:112-115):
//
//	"@" one-or-more of  \w  |  -.:?!`'/*@+|(){}<>&_^$#%~
var citationKeyRegexp = regexp.MustCompile(
	"@([\\w\\-.:?!`'/*@+|(){}<>&_^$#%~]+)")

// findCitationEnd locates the byte offset (within s) of the ] that
// closes the citation opened at s[0]=='['. Returns -1 if none.
// Matches only top-level brackets; nested [ inside citations are
// not permitted by Org's grammar.
func findCitationEnd(s string) int {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// parseCitation returns the number of bytes consumed and the Citation
// node. Called by parseOpeningBracket when the input starts with
// "[cite" or "[citet". Returns (0, nil) if the input doesn't parse
// as a valid citation (e.g. no matching ']').
func (d *Document) parseCitation(input string, start int) (int, Node) {
	rest := input[start:]
	m := citationPrefixRegexp.FindStringSubmatchIndex(rest)
	if m == nil {
		return 0, nil
	}
	// m: 0..1 whole match, 2..3 "t" (citet), 4..5 style
	end := findCitationEnd(rest)
	if end < 0 {
		return 0, nil
	}
	prefixEnd := m[1]
	inside := rest[prefixEnd:end]

	style := ""
	if m[4] >= 0 {
		style = rest[m[4]:m[5]]
	} else if m[2] >= 0 {
		// [citet:...] with no explicit /style => alias to /t.
		style = "t"
	}

	// Split by unescaped ; (Org syntax has no escape mechanism for ;
	// inside a citation; a literal ; can be produced only through
	// macros, which we don't attempt to expand here).
	segments := strings.Split(inside, ";")

	c := Citation{Style: style}
	first := true
	for si, seg := range segments {
		keyMatch := citationKeyRegexp.FindStringSubmatchIndex(seg)
		if keyMatch == nil {
			// A segment with no @KEY is either the global prefix
			// (only if it's the first segment) or the global suffix
			// (only if it's the last segment). Other positions are
			// malformed; we treat them as suffix of the previous ref
			// for graceful degradation.
			switch {
			case si == 0:
				c.GlobalPrefix = seg
			case si == len(segments)-1:
				c.GlobalSuffix = seg
			default:
				// Malformed: fold into previous ref's suffix.
				if len(c.Refs) > 0 {
					c.Refs[len(c.Refs)-1].Suffix += ";" + seg
				}
			}
			continue
		}
		ref := CitationRef{
			Key:    seg[keyMatch[2]:keyMatch[3]],
			Prefix: seg[:keyMatch[0]],
			Suffix: seg[keyMatch[1]:],
		}
		c.Refs = append(c.Refs, ref)
		first = false
	}
	_ = first
	// end is the offset of ] within rest; total consumed is end+1
	return end + 1, c
}

// citationLiteral rebuilds the Org-source form of a Citation.
// Used by WriteCitation's fallback (no ResolveCite installed) so
// downstream output degrades gracefully to the input text.
func citationLiteral(c Citation) string {
	var b strings.Builder
	b.WriteString("[cite")
	if c.Style != "" {
		b.WriteString("/")
		b.WriteString(c.Style)
	}
	b.WriteString(":")
	segs := []string{}
	if c.GlobalPrefix != "" {
		segs = append(segs, c.GlobalPrefix)
	}
	for _, r := range c.Refs {
		segs = append(segs, fmt.Sprintf("%s@%s%s", r.Prefix, r.Key, r.Suffix))
	}
	if c.GlobalSuffix != "" {
		segs = append(segs, c.GlobalSuffix)
	}
	b.WriteString(strings.Join(segs, ";"))
	b.WriteString("]")
	return b.String()
}
