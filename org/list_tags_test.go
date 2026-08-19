package org

import (
	"strings"
	"testing"
)

// TestListTags verifies default list rendering is unchanged and that
// a caller-supplied ListTags map overrides it. The override mirrors
// Emacs ox-html, which adds class="org-ul"/"org-ol"/"org-dl".
func TestListTags(t *testing.T) {
	t.Run("default", func(t *testing.T) {
		writer := NewHTMLWriter()
		actual, err := New().Silent().Parse(strings.NewReader("- a\n- b"), "./list.org").Write(writer)
		if err != nil {
			t.Errorf("got error: %s", err)
		} else if !strings.Contains(actual, "<ul>") {
			t.Errorf("expected default <ul>, got:\n%s", actual)
		}
	})
	t.Run("override", func(t *testing.T) {
		writer := NewHTMLWriter()
		writer.ListTags = map[string][]string{
			"unordered": {`<ul class="org-ul">`, "</ul>"},
		}
		actual, err := New().Silent().Parse(strings.NewReader("- a\n- b"), "./list.org").Write(writer)
		if err != nil {
			t.Errorf("got error: %s", err)
		} else if !strings.Contains(actual, `<ul class="org-ul">`) {
			t.Errorf("expected overridden <ul class=\"org-ul\">, got:\n%s", actual)
		}
	})
	t.Run("absent kind falls back to default", func(t *testing.T) {
		writer := NewHTMLWriter()
		writer.ListTags = map[string][]string{
			"unordered": {`<ul class="org-ul">`, "</ul>"},
		}
		actual, err := New().Silent().Parse(strings.NewReader("1. a\n2. b"), "./list.org").Write(writer)
		if err != nil {
			t.Errorf("got error: %s", err)
		} else if !strings.Contains(actual, "<ol>") {
			t.Errorf("expected default <ol>, got:\n%s", actual)
		}
	})
}
