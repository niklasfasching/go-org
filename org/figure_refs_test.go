package org

import (
	"strings"
	"testing"
)

// Named figures are link targets: the name is the figure's id, and a
// fuzzy link to that name resolves to the figure. A link without a
// description renders the figure's ordinal, mirroring Emacs ox-html.
func TestFigureReferences(t *testing.T) {
	input := `See Figure [[fig:first]] before it appears.

#+NAME: fig:first
#+CAPTION: First figure
[[file:a.png]]

#+LABEL: fig:second
#+CAPTION: Second figure
[[file:b.png]]

#+CAPTION: Third figure
#+LABEL: fig:third
[[file:c.png]]

See [[fig:second][the second figure]] and Figure [[fig:third]].
`
	actual, err := New().Silent().Parse(strings.NewReader(input), "figures.org").Write(NewHTMLWriter())
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	for _, want := range []string{
		`<figure id="fig:first">`,
		`<figure id="fig:second">`,
		`<figure id="fig:third">`,
		`First figure`,
		`Second figure`,
		`Third figure`,
		`See Figure <a href="#fig:first">1</a> before it appears.`,
		`See <a href="#fig:second">the second figure</a> and Figure <a href="#fig:third">3</a>.`,
	} {
		if !strings.Contains(actual, want) {
			t.Errorf("missing %q in:\n%s", want, actual)
		}
	}
}

// A name on a non-figure element must not be treated as a figure link
// target, so an unresolved [[name]] keeps go-org's ordinary link shape.
func TestFigureReferencesIgnoreNonFigures(t *testing.T) {
	input := `#+NAME: myblock
#+BEGIN_SRC bash
echo hi
#+END_SRC

See [[myblock][the block]] and [[fig:missing][missing]].
`
	actual, err := New().Silent().Parse(strings.NewReader(input), "nonfigures.org").Write(NewHTMLWriter())
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if strings.Contains(actual, `id="myblock"`) {
		t.Errorf("named source block unexpectedly got an id:\n%s", actual)
	}
	if !strings.Contains(actual, `href="fig:missing"`) {
		t.Errorf("unresolved figure link did not fall through:\n%s", actual)
	}
}
