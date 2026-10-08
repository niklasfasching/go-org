package org

import (
	"errors"
	"strings"
	"testing"
)

func refConfig() *Configuration {
	cfg := New()
	cfg.ReferenceBlocks = map[string]string{"foo": "bar"}
	return cfg
}

func mustRender(t *testing.T, cfg *Configuration, input string) string {
	t.Helper()
	d := cfg.Parse(strings.NewReader(input), "test.org")
	if d.Error != nil {
		t.Fatalf("parse error: %v", d.Error)
	}
	out, err := d.Write(NewHTMLWriter())
	if err != nil {
		t.Fatalf("write error: %v", err)
	}
	return out
}

func mustRefError(t *testing.T, cfg *Configuration, input string) {
	t.Helper()
	d := cfg.Parse(strings.NewReader(input), "test.org")
	if d.Error == nil {
		t.Fatalf("expected a ReferenceBlockError, got none")
	}
	var rbe *ReferenceBlockError
	if !errors.As(d.Error, &rbe) {
		t.Fatalf("expected *ReferenceBlockError, got %T: %v", d.Error, d.Error)
	}
}

func TestReferenceBlockHoistsIntoAnchor(t *testing.T) {
	out := mustRender(t, refConfig(),
		"A [[bar:x]] B\n\n#+begin_foo x\nBody *bold*.\n#+end_foo\n")
	if !strings.Contains(out, `<a href="bar:x">Body <strong>bold</strong>.</a>`) {
		t.Fatalf("anchor did not receive the hoisted body:\n%s", out)
	}
	if strings.Contains(out, "foo-block") || strings.Contains(out, "begin_foo") {
		t.Fatalf("reference block rendered at its source position:\n%s", out)
	}
}

func TestReferenceBlockHoistsInsideListItem(t *testing.T) {
	out := mustRender(t, refConfig(),
		"- A [[bar:x]] B\n\n#+begin_foo x\nBody\n#+end_foo\n")
	if !strings.Contains(out, `<a href="bar:x">Body</a>`) {
		t.Fatalf("list-item anchor did not receive the hoisted body:\n%s", out)
	}
}

func TestReferenceBlockBijectionErrors(t *testing.T) {
	mustRefError(t, refConfig(), "#+begin_foo x\nBody\n#+end_foo\n")
	mustRefError(t, refConfig(), "A [[bar:x]] B\n")
	mustRefError(t, refConfig(),
		"A [[bar:x]] B\n\n#+begin_foo x\nOne\n#+end_foo\n\n#+begin_foo x\nTwo\n#+end_foo\n")
	mustRefError(t, refConfig(),
		"[[bar:x]] and [[bar:x]]\n\n#+begin_foo x\nBody\n#+end_foo\n")
}

func TestReferenceBlockRejectsDescription(t *testing.T) {
	mustRefError(t, refConfig(),
		"A [[bar:x][desc]] B\n\n#+begin_foo x\nBody\n#+end_foo\n")
}

func TestReferenceBlockRejectsBlockContent(t *testing.T) {
	mustRefError(t, refConfig(),
		"A [[bar:x]] B\n\n#+begin_foo x\n- one\n- two\n#+end_foo\n")
}

func TestReferenceBlockNilKeepsStockRendering(t *testing.T) {
	out := mustRender(t, New(),
		"A [[bar:x]] B\n\n#+begin_foo x\nBody\n#+end_foo\n")
	if !strings.Contains(out, `href="bar:x"`) || !strings.Contains(out, "foo-block") {
		t.Fatalf("nil ReferenceBlocks must keep stock rendering:\n%s", out)
	}
}

func TestReferenceBlockHookReceivesDocument(t *testing.T) {
	cfg := refConfig()
	var got *Document
	cfg.ResolveReferenceLink = func(d *Document, protocol string, description []Node, link string) Node {
		got = d
		return RegularLink{protocol, description, link, false}
	}
	d := cfg.Parse(strings.NewReader(
		"#+LINK: linux https://example.com/%s\n\nA [[bar:x]] B\n\n#+begin_foo x\nBody\n#+end_foo\n"),
		"test.org")
	if d.Error != nil {
		t.Fatalf("parse error: %v", d.Error)
	}
	if got == nil {
		t.Fatalf("ResolveReferenceLink did not receive the parsed document")
	}
	if got.Links["linux"] != "https://example.com/%s" {
		t.Fatalf("ResolveReferenceLink saw an incomplete Links table: %v", got.Links)
	}
}

func TestReferenceBlockHookFallsBackToResolveLink(t *testing.T) {
	cfg := refConfig()
	var saw string
	cfg.ResolveLink = func(protocol string, description []Node, link string) Node {
		saw = protocol
		return RegularLink{protocol, description, link, false}
	}
	d := cfg.Parse(strings.NewReader(
		"A [[bar:x]] B\n\n#+begin_foo x\nBody\n#+end_foo\n"), "test.org")
	if d.Error != nil {
		t.Fatalf("parse error: %v", d.Error)
	}
	if saw != "bar" {
		t.Fatalf("unset ResolveReferenceLink did not fall back to ResolveLink (saw %q)", saw)
	}
}
