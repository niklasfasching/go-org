package org

import (
	"strings"
	"testing"
)

// TestFigureNumbering verifies that captioned figures get a
// "Figure N: " prefix (numbered in document order) when
// FigureNumbering is set, matching Emacs ox-html, and are emitted
// verbatim otherwise.
func TestFigureNumbering(t *testing.T) {
	const input = "#+CAPTION: First\n[[file:a.png]]\n\n#+CAPTION: Second\n[[file:b.png]]\n"
	t.Run("numbered", func(t *testing.T) {
		writer := NewHTMLWriter()
		writer.FigureNumbering = true
		actual, err := New().Silent().Parse(strings.NewReader(input), "./fig.org").Write(writer)
		if err != nil {
			t.Fatalf("got error: %s", err)
		}
		if !strings.Contains(actual, `<span class="figure-number">Figure 1: </span>First`) ||
			!strings.Contains(actual, `<span class="figure-number">Figure 2: </span>Second`) {
			t.Errorf("expected numbered captions, got:\n%s", actual)
		}
	})
	t.Run("default verbatim", func(t *testing.T) {
		writer := NewHTMLWriter()
		actual, err := New().Silent().Parse(strings.NewReader(input), "./fig.org").Write(writer)
		if err != nil {
			t.Fatalf("got error: %s", err)
		}
		if strings.Contains(actual, "figure-number") {
			t.Errorf("expected no figure-number span, got:\n%s", actual)
		}
	})
}
