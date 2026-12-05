package org

import (
	"strings"
	"testing"
)

// TestStripCommonLeadingWhitespaceTabWidth verifies that the common
// indent is measured, and surviving tabs expanded, in COLUMNS using
// the configured tab width; not by assuming a tab is worth a fixed
// number of columns. A fixture cannot cover this: the Emacs batch
// exporter always runs at the default tab-width (8), so the non-8 case
// is exercised here directly.
//
// Body (SRC, expandTabs=true): line 1 is a bare tab; line 2 is spaces
// equal to one tab stop. With tab-width=8 both are 8 columns => common
// indent 8 => both strip to column 0. With tab-width=4 the tab is 4
// columns but the 8 spaces are 8 => common indent 4 => the spaces line
// keeps 4.
func TestStripCommonLeadingWhitespaceTabWidth(t *testing.T) {
	lines := []string{"\tA", "        B"} // tab+A, 8-space+B

	got8 := stripCommonLeadingWhitespace(lines, true, 8)
	if got8[0] != "A" || got8[1] != "B" {
		t.Errorf("tabWidth=8: got %q, want [\"A\" \"B\"]", got8)
	}

	got4 := stripCommonLeadingWhitespace(lines, true, 4)
	if got4[0] != "A" || got4[1] != "    B" {
		t.Errorf("tabWidth=4: got %q, want [\"A\" \"    B\"]", got4)
	}

	// A surviving leading tab (deeper than the common indent) expands
	// to tab-width spaces in a SRC block. Common indent is 0 (line
	// "x"), so "\ty" keeps a full tab stop worth of spaces.
	surv := []string{"x", "\ty"}
	if out := stripCommonLeadingWhitespace(surv, true, 4); out[1] != "    y" {
		t.Errorf("tabWidth=4 surviving tab: got %q, want \"    y\"", out[1])
	}
	if out := stripCommonLeadingWhitespace(surv, true, 8); out[1] != strings.Repeat(" ", 8)+"y" {
		t.Errorf("tabWidth=8 surviving tab: got %q", out[1])
	}

	// EXAMPLE blocks (expandTabs=false) keep the surviving tab byte.
	if out := stripCommonLeadingWhitespace(surv, false, 8); out[1] != "\ty" {
		t.Errorf("EXAMPLE surviving tab should stay a tab: got %q", out[1])
	}
}
