package org

import (
	"strings"
	"testing"
)

// TestMacroInlineParagraph pins macro expansion inside a paragraph: a
// macro whose body parses as a single paragraph must splice its
// children into the surrounding flow, not break it into its own
// <p> element. Emacs ox-html expands macros inline; the paragraph
// split is a go-org-only divergence.
func TestMacroInlineParagraph(t *testing.T) {
	in := "#+MACRO: man [[https://man7.org/linux/man-pages/man$2/$1.$2.html][=$1($2)=]]\n" +
		"\nManual {{{man(syscalls,2)}}} here.\n"
	want := `Manual <a href="https://man7.org/linux/man-pages/man2/syscalls.2.html"><code class="verbatim">syscalls(2)</code></a> here.`
	split := `<p><a href="https://man7.org/linux/man-pages/man2/syscalls.2.html">`
	cfg := New().Silent()
	out, err := cfg.Parse(strings.NewReader(in), "t.org").Write(NewHTMLWriter())
	if err != nil {
		t.Fatalf("Write error: %s", err)
	}
	if !strings.Contains(out, want) {
		t.Errorf("output missing inline %q, got:\n%s", want, out)
	}
	if strings.Contains(out, split) {
		t.Errorf("macro broke the paragraph into its own <p>, got:\n%s", out)
	}
}
