package org

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var headlineIDRegexp = regexp.MustCompile(`id="headline-[0-9]+"`)

type ExtendedHTMLWriter struct {
	*HTMLWriter
	callCount int
}

func (w *ExtendedHTMLWriter) WriteText(t Text) {
	w.callCount++
	w.HTMLWriter.WriteText(t)
}

func TestHTMLWriter(t *testing.T) {
	testWriter(t, func() Writer { return NewHTMLWriter() }, ".html")
}

// TestHTMLWriterUniqueHeadlineIDs guards against duplicate headline ids
// in the rendered HTML. Included .org documents used to restart their
// headline numbering at headline-1 and collide with ids of the
// including document.
func TestHTMLWriterUniqueHeadlineIDs(t *testing.T) {
	for _, path := range orgTestFiles() {
		t.Run(filepath.Base(path), func(t *testing.T) {
			reader := strings.NewReader(fileString(t, path))
			actual, err := New().Silent().Parse(reader, path).Write(NewHTMLWriter())
			if err != nil {
				t.Fatalf("%s\n got error: %s", path, err)
			}
			seen := map[string]bool{}
			for _, id := range headlineIDRegexp.FindAllString(actual, -1) {
				if seen[id] {
					t.Fatalf("%s: duplicate headline id %s", path, id)
				}
				seen[id] = true
			}
		})
	}
}

func TestExtendedHTMLWriter(t *testing.T) {
	p := Paragraph{Children: []Node{Text{Content: "text"}, Text{Content: "more text"}}}
	htmlWriter := NewHTMLWriter()
	extendedWriter := &ExtendedHTMLWriter{htmlWriter, 0}
	htmlWriter.ExtendingWriter = extendedWriter
	WriteNodes(extendedWriter, p)
	if extendedWriter.callCount != 2 {
		t.Errorf("WriteText method of extending writer was not called: CallCount %d", extendedWriter.callCount)
	}
}

var prettyRelativeLinkTests = map[string]string{
	"[[/hello.org][hello]]": `<p><a href="/hello/">hello</a></p>`,
	"[[hello.org][hello]]":  `<p><a href="../hello/">hello</a></p>`,
	"[[file:/hello.org]]":   `<p><a href="/hello/">/hello/</a></p>`,
	"[[file:hello.org]]":    `<p><a href="../hello/">../hello/</a></p>`,
	"[[http://hello.org]]":  `<p><a href="http://hello.org">http://hello.org</a></p>`,
	"[[/foo.png]]":          `<p><img src="/foo.png" alt="/foo.png" title="/foo.png" /></p>`,
	"[[foo.png]]":           `<p><img src="../foo.png" alt="../foo.png" title="../foo.png" /></p>`,
	"[[/foo.png][foo]]":     `<p><a href="/foo.png">foo</a></p>`,
	"[[foo.png][foo]]":      `<p><a href="../foo.png">foo</a></p>`,
}

func TestPrettyRelativeLinks(t *testing.T) {
	for org, expected := range prettyRelativeLinkTests {
		t.Run(org, func(t *testing.T) {
			writer := NewHTMLWriter()
			writer.PrettyRelativeLinks = true
			actual, err := New().Silent().Parse(strings.NewReader(org), "./prettyRelativeLinkTests.org").Write(writer)
			if err != nil {
				t.Errorf("%s\n got error: %s", org, err)
			} else if actual := strings.TrimSpace(actual); actual != expected {
				t.Errorf("%s:\n%s'", org, diff(actual, expected))
			}
		})
	}
}

// Inputs are anchored at a level-1 headline so the document's
// min-headline-level is 1 and heading depth (relative to the
// shallowest headline, matching Emacs Org) equals the star count.
// Each case checks the heading emitted for the DEEPEST headline.
var topLevelHLevelTests = map[struct {
	TopLevelHLevel int
	input          string
}]string{
	{1, "* Top-level headline"}:                                                     "<h1 id=\"headline-1\">\nTop-level headline\n</h1>",
	{1, "* Top-level headline\n** Second-level headline"}:                           "<h2 id=\"headline-2\">\nSecond-level headline\n</h2>",
	{1, "* Top-level headline\n** Second-level headline\n*** Third-level headline"}: "<h3 id=\"headline-3\">\nThird-level headline\n</h3>",

	{2, "* Top-level headline"}:                           "<h2 id=\"headline-1\">\nTop-level headline\n</h2>",
	{2, "* Top-level headline\n** Second-level headline"}: "<h3 id=\"headline-2\">\nSecond-level headline\n</h3>",

	{3, "* Top-level headline"}:                           "<h3 id=\"headline-1\">\nTop-level headline\n</h3>",
	{3, "* Top-level headline\n** Second-level headline"}: "<h4 id=\"headline-2\">\nSecond-level headline\n</h4>",

	{6, "* Top-level headline"}: "<h6 id=\"headline-1\">\nTop-level headline\n</h6>",
}

func TestTopLevelHLevel(t *testing.T) {
	for org, expected := range topLevelHLevelTests {
		t.Run(org.input, func(t *testing.T) {
			writer := NewHTMLWriter()
			writer.TopLevelHLevel = org.TopLevelHLevel
			actual, err := New().Silent().Parse(strings.NewReader(org.input), "./topLevelHLevelTests.org").Write(writer)
			if err != nil {
				t.Errorf("TopLevelHLevel=%d %s\n got error: %s", org.TopLevelHLevel, org.input, err)
			} else if actual := strings.TrimSpace(actual); !strings.Contains(actual, expected) {
				t.Errorf("TopLevelHLevel=%d %s:\n%s'", org.TopLevelHLevel, org.input, diff(actual, expected))
			}
		})
	}
}
