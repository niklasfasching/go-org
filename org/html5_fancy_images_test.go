package org

import (
	"strings"
	"testing"
)

// TestHTML5FancyImages verifies that, when HTML5FancyImages is set, a
// standalone image (a paragraph whose sole non-whitespace content is
// an image link) is wrapped in a bare <figure>, matching Emacs
// ox-html under org-html-html5-fancy. Inline images inside a
// sentence and the default (flag off) behavior are unaffected.
func TestHTML5FancyImages(t *testing.T) {
	t.Run("standalone wrapped in figure", func(t *testing.T) {
		writer := NewHTMLWriter()
		writer.HTML5FancyImages = true
		actual, err := New().Silent().Parse(strings.NewReader("[[file:b.png]]\n"), "./img.org").Write(writer)
		if err != nil {
			t.Fatalf("got error: %s", err)
		}
		if !strings.Contains(actual, "<figure>") || strings.Contains(actual, "<p>") {
			t.Errorf("expected bare <figure>, got:\n%s", actual)
		}
	})
	t.Run("inline image not wrapped", func(t *testing.T) {
		writer := NewHTMLWriter()
		writer.HTML5FancyImages = true
		actual, err := New().Silent().Parse(strings.NewReader("see [[file:x.png]] here\n"), "./img.org").Write(writer)
		if err != nil {
			t.Fatalf("got error: %s", err)
		}
		if strings.Contains(actual, "<figure>") || !strings.Contains(actual, "<p>") {
			t.Errorf("expected inline <p> image, got:\n%s", actual)
		}
	})
	t.Run("default off emits paragraph", func(t *testing.T) {
		writer := NewHTMLWriter()
		actual, err := New().Silent().Parse(strings.NewReader("[[file:b.png]]\n"), "./img.org").Write(writer)
		if err != nil {
			t.Fatalf("got error: %s", err)
		}
		if strings.Contains(actual, "<figure>") || !strings.Contains(actual, "<p>") {
			t.Errorf("expected <p><img>, got:\n%s", actual)
		}
	})
}

// TestImageAltFromBasename verifies that, when ImageAltFromBasename
// is set, an image link's alt attribute is the file's basename and no
// title attribute is emitted, matching Emacs ox-html's
// org-html--format-image. The default keeps the full-URL alt/title.
func TestImageAltFromBasename(t *testing.T) {
	const input = "[[file:../media/pic.png]]\n"
	t.Run("basename alt, no title", func(t *testing.T) {
		writer := NewHTMLWriter()
		writer.ImageAltFromBasename = true
		actual, err := New().Silent().Parse(strings.NewReader(input), "./img.org").Write(writer)
		if err != nil {
			t.Fatalf("got error: %s", err)
		}
		if !strings.Contains(actual, `alt="pic.png"`) || strings.Contains(actual, "title=") {
			t.Errorf("expected basename alt and no title, got:\n%s", actual)
		}
	})
	t.Run("default keeps full url", func(t *testing.T) {
		writer := NewHTMLWriter()
		actual, err := New().Silent().Parse(strings.NewReader(input), "./img.org").Write(writer)
		if err != nil {
			t.Fatalf("got error: %s", err)
		}
		if !strings.Contains(actual, `alt="../media/pic.png"`) || !strings.Contains(actual, `title="../media/pic.png"`) {
			t.Errorf("expected full-url alt and title, got:\n%s", actual)
		}
	})
}
