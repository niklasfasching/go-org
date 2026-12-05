package org

// IncludedDocument is an AST node representing the inlined content of a
// #+INCLUDE: "path.org" (with optional :minlevel N) directive. The
// wrapper carries a []Node payload; writers emit each child node in
// order via WriteNodes. Introduced alongside the .org #+INCLUDE
// branch in parseInclude.
type IncludedDocument struct {
	Nodes []Node
}

// String returns the pretty-printed Org representation of the wrapped
// nodes. Included for API symmetry with the other AST types.
func (i IncludedDocument) String() string { return String(i.Nodes...) }

// lowestHeadlineLevel returns the smallest Headline.Lvl found by
// walking the top-level nodes of an included document. Zero indicates
// no headlines were found (e.g. plain-text include).
func lowestHeadlineLevel(nodes []Node) int {
	lo := 0
	for _, n := range nodes {
		if h, ok := n.(Headline); ok {
			if lo == 0 || h.Lvl < lo {
				lo = h.Lvl
			}
			if sub := lowestHeadlineLevel(h.Children); sub > 0 && (lo == 0 || sub < lo) {
				lo = sub
			}
		}
	}
	return lo
}

// shiftHeadlineLevels adds delta (which may be negative) to every
// Headline.Lvl in the tree rooted at nodes. Used to implement
// :minlevel N on .org #+INCLUDE. Emacs semantics: shift so the
// LOWEST headline in the included document lands at :minlevel, and
// keep all other headlines at their relative offset.
func shiftHeadlineLevels(nodes []Node, delta int) {
	if delta == 0 {
		return
	}
	for i, n := range nodes {
		if h, ok := n.(Headline); ok {
			h.Lvl += delta
			shiftHeadlineLevels(h.Children, delta)
			nodes[i] = h
		}
	}
}
