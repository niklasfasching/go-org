package org

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestIncludedFiles(t *testing.T) {
	dir := t.TempDir()
	mustWrite := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite("inc.cpp", "int x;\n")
	mustWrite("nested.cpp", "int y;\n")
	mustWrite("nested.org", "#+INCLUDE: \"nested.cpp\" src cpp\n")
	mustWrite("raw.org", "#+BEGIN_SRC org\n#+INCLUDE: \"raw.cpp\" src cpp\n#+END_SRC\n")
	root := filepath.Join(dir, "root.org")
	if err := os.WriteFile(root, []byte(
		"#+INCLUDE: \"inc.cpp\" src cpp\n"+
			"#+INCLUDE: \"nested.org\"\n"+
			"#+INCLUDE: \"raw.org\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := New().Silent().Parse(strings.NewReader(mustRead(t, root)), root)
	if d.Error != nil {
		t.Fatal(d.Error)
	}
	got, err := d.IncludedFiles()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		filepath.Join(dir, "inc.cpp"),
		filepath.Join(dir, "nested.org"),
		filepath.Join(dir, "nested.cpp"),
		filepath.Join(dir, "raw.org"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("IncludedFiles() = %q, want %q", got, want)
	}
}

func TestIncludedFilesMissing(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "root.org")
	if err := os.WriteFile(root, []byte("#+INCLUDE: \"missing.cpp\" src cpp\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := New().Silent().Parse(strings.NewReader(mustRead(t, root)), root)
	if d.Error != nil {
		t.Fatal(d.Error)
	}
	if _, err := d.IncludedFiles(); err == nil {
		t.Fatal("IncludedFiles() succeeded for missing include")
	}
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
