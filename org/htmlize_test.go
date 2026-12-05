package org

import (
	"strings"
	"testing"
)

// TestHighlightCodeBlockHTMLize locks the opt-in htmlize highlighter to
// Emacs org-htmlize face class names. Ground truth is Emacs Org HTML
// export + htmlize.el for the same #+BEGIN_SRC python block.
func TestHighlightCodeBlockHTMLize(t *testing.T) {
	src := "#+BEGIN_SRC python\n# a comment\ndef f(x):\n    return x + 1\n#+END_SRC\n"
	w := NewHTMLWriter()
	w.HighlightCodeBlock = HighlightCodeBlockHTMLize
	got, err := New().Silent().Parse(strings.NewReader(src), "t.org").Write(w)
	if err != nil {
		t.Fatal(err)
	}
	want := `<div class="src src-python">
<div class="highlight">
<pre>
<span class="org-comment"># a comment</span>
<span class="org-keyword">def</span> <span class="org-function-name">f</span>(<span class="org-variable-name">x</span>):
    <span class="org-keyword">return</span> <span class="org-variable-name">x</span> <span class="org-operator">+</span> 1
</pre>
</div>
</div>
`
	if got != want {
		t.Errorf("htmlize highlight mismatch:\n got: %q\nwant: %q", got, want)
	}
}

// TestHighlightCodeBlockHTMLizeUnknownLang: a block whose language has
// no lexer match still renders (fallback lexer), never panics, and stays
// wrapped. Uses #+BEGIN_SRC so the block actually routes through
// HighlightCodeBlock; the old #+BEGIN_EXAMPLE shape never did.
func TestHighlightCodeBlockHTMLizeUnknownLang(t *testing.T) {
	src := "#+BEGIN_SRC notalang\nplain\n#+END_SRC\n"
	w := NewHTMLWriter()
	w.HighlightCodeBlock = HighlightCodeBlockHTMLize
	got, err := New().Silent().Parse(strings.NewReader(src), "t.org").Write(w)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `<div class="src src-notalang">`) {
		t.Errorf("src wrapper missing: %q", got)
	}
	if !strings.Contains(got, "<pre>") || !strings.Contains(got, "plain") {
		t.Errorf("code content lost: %q", got)
	}
}
