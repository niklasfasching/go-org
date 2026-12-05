package org

import (
	"strings"
	"testing"
)

// TestHeadlineRelativeLevel verifies that heading depth is relative
// to the shallowest headline present, not the absolute star count;
// matching Emacs Org's org-export--get-min-level. A document whose
// shallowest headline is "**" still renders it at TopLevelHLevel.
func TestHeadlineRelativeLevel(t *testing.T) {
	for _, tc := range []struct {
		input    string
		expected string
	}{
		{"** Second-level headline", "<h2 id=\"headline-1\">\nSecond-level headline\n</h2>"},
		{"*** Third-level headline", "<h2 id=\"headline-1\">\nThird-level headline\n</h2>"},
		{"** a\n*** b", "<h3 id=\"headline-2\">\nb\n</h3>"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			writer := NewHTMLWriter()
			actual, err := New().Silent().Parse(strings.NewReader(tc.input), "./rel.org").Write(writer)
			if err != nil {
				t.Errorf("%s\n got error: %s", tc.input, err)
			} else if !strings.Contains(strings.TrimSpace(actual), tc.expected) {
				t.Errorf("%s:\n%s'", tc.input, diff(strings.TrimSpace(actual), tc.expected))
			}
		})
	}
}
