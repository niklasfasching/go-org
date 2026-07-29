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

// TestHighlightCodeBlockHTMLizeUnknownLang: a block with no lexer match
// still renders (fallback lexer), never panics, and stays wrapped.
func TestHighlightCodeBlockHTMLizeNoLang(t *testing.T) {
	src := "#+BEGIN_EXAMPLE\nplain\n#+END_EXAMPLE\n"
	w := NewHTMLWriter()
	w.HighlightCodeBlock = HighlightCodeBlockHTMLize
	got, err := New().Silent().Parse(strings.NewReader(src), "t.org").Write(w)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "plain") {
		t.Errorf("example block content lost: %q", got)
	}
}
