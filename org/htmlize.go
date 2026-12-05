package org

import (
	"bytes"
	"html"
	"strings"
	"sync"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// HighlightCodeBlockHTMLize is an opt-in HighlightCodeBlock
// implementation that emits token <span>s carrying Emacs org-htmlize
// face class names (org-keyword, org-comment, org-string, ...) instead
// of Chroma's own short class names.
//
// It is provided for sites whose stylesheet was generated from Emacs
// htmlize output (as Org's own HTML export + htmlize.el produces), so
// go-org can reproduce that markup without the caller re-mapping every
// token. Assign it to HTMLWriter.HighlightCodeBlock to enable:
//
//	w := org.NewHTMLWriter()
//	w.HighlightCodeBlock = org.HighlightCodeBlockHTMLize
//
// Tokenisation uses Chroma (already a go-org dependency); each Chroma
// token type is translated to its org-htmlize class via the table
// below. A token whose type has no org-htmlize equivalent is emitted
// as bare escaped text (unstyled), matching htmlize, which colours only
// faces Emacs font-lock assigns.
//
// The surrounding <div class="src src-LANG"> wrapper is added by
// WriteBlock; this function emits the inner
// <div class="highlight"><pre>...</pre></div> exactly as go-org's
// default highlighter shape, so only the per-token classes differ.
func HighlightCodeBlockHTMLize(source, lang string, inline bool, params map[string]string) string {
	htmlizeChromaInit()
	if lang == "" {
		return "<pre>\n" + html.EscapeString(source) + "\n</pre>\n"
	}
	lex := lexers.Get(strings.ToLower(lang))
	if lex == nil {
		lex = lexers.Fallback
	}
	iter, err := lex.Tokenise(nil, source)
	if err != nil {
		return "<pre>\n" + html.EscapeString(source) + "\n</pre>\n"
	}
	var buf bytes.Buffer
	buf.WriteString("<div class=\"highlight\">\n<pre>\n")
	for _, tok := range iter.Tokens() {
		htmlizeWriteToken(&buf, tok)
	}
	buf.WriteString("\n</pre>\n</div>")
	return buf.String()
}

var htmlizeChromaOnce sync.Once

func htmlizeChromaInit() { htmlizeChromaOnce.Do(func() { _ = lexers.Names(false) }) }

func htmlizeWriteToken(buf *bytes.Buffer, tok chroma.Token) {
	text := html.EscapeString(tok.Value)
	cls := htmlizeOrgClassFor(tok.Type)
	if cls == "" {
		buf.WriteString(text)
		return
	}
	buf.WriteString(`<span class="`)
	buf.WriteString(cls)
	buf.WriteString(`">`)
	buf.WriteString(text)
	buf.WriteString(`</span>`)
}

// htmlizeOrgClassFor resolves a Chroma token type to its org-htmlize
// class name, or "" when there is no mapping. It mirrors Chroma's own
// class resolution (walk Parent() to the nearest type with a short
// name) then translates that short name to an org face.
func htmlizeOrgClassFor(t chroma.TokenType) string {
	short := htmlizeChromaShort(t)
	if short == "" {
		return ""
	}
	if htmlizeUnemitted[short] {
		return ""
	}
	return htmlizeRougeToOrg[short] // "" when unmapped
}

// htmlizeChromaShort returns the Chroma short class name for a token
// type, walking up the type hierarchy exactly as Chroma's HTML
// formatter does.
func htmlizeChromaShort(t chroma.TokenType) string {
	for t != 0 {
		if cls, ok := chroma.StandardTypes[t]; ok {
			return cls // may be "" (e.g. Text): no class, by design
		}
		t = t.Parent()
	}
	return chroma.StandardTypes[t]
}

// orgToRouge maps each Emacs org-htmlize face class to the Chroma/Rouge
// short class names it subsumes. (Rouge and Chroma share Pygments'
// short-name vocabulary.)  Kept as the source table; the reverse map
// htmlizeRougeToOrg is derived once in init.
var orgToRouge = map[string][]string{
	"org-builtin":                   {"nb", "bp"},
	"org-keyword":                   {"k", "kc", "kd", "kn", "kp", "kr"},
	"org-string":                    {"s1", "s2", "s", "sb", "sc", "sd", "sh", "si", "sx", "sr", "ss"},
	"org-comment":                   {"c1", "c", "cm", "cs"},
	"org-comment-delimiter":         {"c1", "c", "cm", "cs"},
	"org-function-name":             {"nf"},
	"org-variable-name":             {"n", "vc", "vg", "vi"},
	"org-type":                      {"nc"},
	"org-constant":                  {"no"},
	"org-operator":                  {"o", "ow"},
	"org-preprocessor":              {"cp"},
	"org-sh-escaped-newline":        {"se"},
	"org-sh-quoted-exec":            {"s2"},
	"org-font-latex-warning":        {"gr"},
	"org-font-latex-sedate":         {"no"},
	"org-nxml-tag-delimiter":        {"p"},
	"org-nxml-tag-slash":            {"p"},
	"org-nxml-element-local-name":   {"nt"},
	"org-nxml-attribute-local-name": {"na"},
	"org-nxml-text":                 {},
}

// htmlizeRougePriority resolves the short names that several org faces
// share to the single org face emitted for that short name. Chroma
// can't make the finer htmlize distinctions (e.g. comment vs
// comment-delimiter); pick the primary (the CSS colours both alike).
var htmlizeRougePriority = map[string]string{
	"c1": "org-comment",
	"c":  "org-comment",
	"cm": "org-comment",
	"cs": "org-comment",
	"s2": "org-string",
	"no": "org-constant",
}

// htmlizeUnemitted lists short names that must NOT become an org class:
// their mapping is an nXML-editing face (org-nxml-*) that Emacs
// font-lock never applies to ordinary code. Chroma emits "p"/"nt"/"na"
// for all languages; htmlize leaves those uncoloured, so emitting the
// nxml face would mis-colour all punctuation.
var htmlizeUnemitted = map[string]bool{
	"p":  true,
	"nt": true,
	"na": true,
}

var htmlizeRougeToOrg = map[string]string{}

func init() {
	for org, shorts := range orgToRouge {
		for _, s := range shorts {
			if _, dup := htmlizeRougeToOrg[s]; dup {
				continue // ambiguous: resolved by priority below
			}
			htmlizeRougeToOrg[s] = org
		}
	}
	for s, org := range htmlizeRougePriority {
		htmlizeRougeToOrg[s] = org
	}
}
