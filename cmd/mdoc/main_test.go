package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDefaultOutputPath(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "markdown extension", input: "notes.md", want: "notes.html"},
		{name: "nested path", input: "docs/notes.markdown", want: "docs/notes.html"},
		{name: "no extension", input: "README", want: "README.html"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := defaultOutputPath(tt.input); got != tt.want {
				t.Fatalf("defaultOutputPath(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestNormalizeArgsAllowsFlagsAfterInput(t *testing.T) {
	got := normalizeArgs([]string{"notes.md", "--theme", "dark", "-o", "notes.html"})
	want := []string{"--theme", "dark", "-o", "notes.html", "notes.md"}

	assertStringSliceEqual(t, got, want)
}

func TestNormalizeArgsKeepsEqualsFlags(t *testing.T) {
	got := normalizeArgs([]string{"notes.md", "--theme=dark"})
	want := []string{"--theme=dark", "notes.md"}

	assertStringSliceEqual(t, got, want)
}

func TestNormalizeArgsHandlesHighlightStyleAfterInput(t *testing.T) {
	got := normalizeArgs([]string{"notes.md", "--highlight-style", "monokai"})
	want := []string{"--highlight-style", "monokai", "notes.md"}

	assertStringSliceEqual(t, got, want)
}

func TestRunWritesRenderedHTMLToStdout(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "notes.md")
	if err := os.WriteFile(input, []byte("# Notes\n\nHello.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if err := run([]string{input, "-o", "-"}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}

	assertStringContains(t, stdout.String(), "<!doctype html>")
	assertStringContains(t, stdout.String(), "<title>Notes</title>")
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "notes.html")); !os.IsNotExist(err) {
		t.Fatalf("default output file exists or stat failed unexpectedly: %v", err)
	}
}

func TestRunPrintsVersion(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if err := run([]string{"--version"}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}

	got := stdout.String()
	if !strings.HasPrefix(got, "mdoc ") {
		t.Fatalf("version output = %q, want mdoc prefix", got)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func assertStringSliceEqual(t *testing.T, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func assertStringContains(t *testing.T, got, want string) {
	t.Helper()
	if !strings.Contains(got, want) {
		t.Fatalf("expected %q to contain %q", got, want)
	}
}
