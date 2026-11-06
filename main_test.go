package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIncludesCommand(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "inc.cpp"), []byte("int x;\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(dir, "root.org")
	if err := os.WriteFile(root, []byte("#+INCLUDE: \"inc.cpp\" src cpp\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	includes([]string{root})
	os.Stdout = old
	w.Close()
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	want := root + "\t" + filepath.Join(dir, "inc.cpp") + "\n"
	if string(out) != want {
		t.Fatalf("includes output = %q, want %q", out, want)
	}
	if strings.TrimSpace(string(out)) == "" {
		t.Fatal("empty includes output")
	}
}
