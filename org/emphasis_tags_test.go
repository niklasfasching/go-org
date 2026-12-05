package org

import (
	"strings"
	"testing"
)

// TestEmphasisTags verifies that the default emphasis rendering is
// unchanged and that a caller-supplied EmphasisTags map overrides it.
// The override values mirror Org's default org-html-text-markup-alist
// (bold -> <b>, italic -> <i>); see ox-html.el's
// org-html-text-markup-alist.
func TestEmphasisTags(t *testing.T) {
	const input = "*bold* and /italic/"
	t.Run("default", func(t *testing.T) {
		writer := NewHTMLWriter()
		actual, err := New().Silent().Parse(strings.NewReader(input), "./emphasis.org").Write(writer)
		expected := "<p><strong>bold</strong> and <em>italic</em></p>"
		if err != nil {
			t.Errorf("got error: %s", err)
		} else if actual := strings.TrimSpace(actual); actual != expected {
			t.Errorf("%s", diff(actual, expected))
		}
	})
	t.Run("override", func(t *testing.T) {
		writer := NewHTMLWriter()
		writer.EmphasisTags = map[string][]string{
			"*": {"<b>", "</b>"},
			"/": {"<i>", "</i>"},
		}
		actual, err := New().Silent().Parse(strings.NewReader(input), "./emphasis.org").Write(writer)
		expected := "<p><b>bold</b> and <i>italic</i></p>"
		if err != nil {
			t.Errorf("got error: %s", err)
		} else if actual := strings.TrimSpace(actual); actual != expected {
			t.Errorf("%s", diff(actual, expected))
		}
	})
	t.Run("partial override falls back to default", func(t *testing.T) {
		writer := NewHTMLWriter()
		writer.EmphasisTags = map[string][]string{"*": {"<b>", "</b>"}}
		actual, err := New().Silent().Parse(strings.NewReader(input), "./emphasis.org").Write(writer)
		expected := "<p><b>bold</b> and <em>italic</em></p>"
		if err != nil {
			t.Errorf("got error: %s", err)
		} else if actual := strings.TrimSpace(actual); actual != expected {
			t.Errorf("%s", diff(actual, expected))
		}
	})
}
