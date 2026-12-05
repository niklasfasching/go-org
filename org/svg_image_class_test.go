package org

import (
	"strings"
	"testing"
)

// TestSVGImageClass verifies that an .svg image link gets
// class="org-svg" (matching Emacs ox-html's org-html--format-image)
// while non-SVG images do not.
func TestSVGImageClass(t *testing.T) {
	writer := NewHTMLWriter()
	actual, err := New().Silent().Parse(strings.NewReader("[[file:a.svg]] [[file:b.png]]\n"), "./svg.org").Write(writer)
	if err != nil {
		t.Fatalf("got error: %s", err)
	}
	if !strings.Contains(actual, `src="a.svg" alt="a.svg" title="a.svg" class="org-svg"`) {
		t.Errorf("expected org-svg class on svg image, got:\n%s", actual)
	}
	if strings.Contains(actual, `b.png" title="b.png" class="org-svg"`) {
		t.Errorf("did not expect org-svg class on png image, got:\n%s", actual)
	}
}
