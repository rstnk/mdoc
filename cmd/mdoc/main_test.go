package main

import (
	"bytes"
	"errors"
	"io"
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
	if err := run([]string{input, "-o", "-"}, strings.NewReader(""), &stdout, &stderr); err != nil {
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
	if err := run([]string{"--version"}, strings.NewReader(""), &stdout, &stderr); err != nil {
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

func TestNormalizeArgsPreservesEndOfOptions(t *testing.T) {
	got := normalizeArgs([]string{"--theme", "dark", "--", "-notes.md"})
	assertStringSliceEqual(t, got, []string{"--theme", "dark", "--", "-notes.md"})
}

func TestRunHelpSucceeds(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := run([]string{"--help"}, strings.NewReader(""), &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	assertStringContains(t, stderr.String(), "Usage of mdoc")
}

func TestRunStdin(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := run([]string{"-", "--no-highlight"}, strings.NewReader("# Piped\n"), &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	assertStringContains(t, stdout.String(), "<title>Piped</title>")
}

func TestRunStdinToFile(t *testing.T) {
	output := filepath.Join(t.TempDir(), "output.html")
	if err := run([]string{"-", "-o", output}, strings.NewReader("# Piped\n"), io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	assertStringContains(t, string(data), "<title>Piped</title>")
}

func TestRunProtectsInput(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "notes.md")
	const source = "# Original\n"
	if err := os.WriteFile(input, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, force := range []bool{false, true} {
		args := []string{input, "-o", input}
		if force {
			args = append(args, "--force")
		}
		err := run(args, strings.NewReader(""), io.Discard, io.Discard)
		if err == nil || !strings.Contains(err.Error(), "input file") {
			t.Fatalf("expected input collision error, got %v", err)
		}
		data, err := os.ReadFile(input)
		if err != nil || string(data) != source {
			t.Fatalf("source changed: %q, error %v", data, err)
		}
	}
}

func TestRunProtectsInputAliases(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "notes.md")
	if err := os.WriteFile(input, []byte("# Original"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name string
		link func(string, string) error
	}{
		{"hard link", os.Link},
		{"symbolic link", os.Symlink},
	} {
		t.Run(tt.name, func(t *testing.T) {
			output := filepath.Join(dir, tt.name+".html")
			if err := tt.link(input, output); err != nil {
				t.Skipf("link unavailable: %v", err)
			}
			err := run([]string{input, "-o", output, "--force"}, strings.NewReader(""), io.Discard, io.Discard)
			if err == nil || !strings.Contains(err.Error(), "input file") {
				t.Fatalf("expected input collision error, got %v", err)
			}
			data, err := os.ReadFile(input)
			if err != nil || string(data) != "# Original" {
				t.Fatalf("source changed: %q, error %v", data, err)
			}
		})
	}
}

func TestRunRequiresForceToOverwrite(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "notes.md")
	output := filepath.Join(dir, "notes.html")
	if err := os.WriteFile(input, []byte("# New"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(output, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := run([]string{input}, strings.NewReader(""), io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "--force") {
		t.Fatalf("expected overwrite error, got %v", err)
	}
	data, err := os.ReadFile(output)
	if err != nil || string(data) != "old" {
		t.Fatalf("existing output changed: %q, error %v", data, err)
	}
	if err := run([]string{input, "--force"}, strings.NewReader(""), io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	assertStringContains(t, string(data), "<title>New</title>")
	matches, err := filepath.Glob(filepath.Join(dir, ".mdoc-*"))
	if err != nil || len(matches) != 0 {
		t.Fatalf("temporary files left behind: %v, error %v", matches, err)
	}
}

func TestRunWritesDefaultFile(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "notes.md")
	if err := os.WriteFile(input, []byte("# Notes"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{input}, strings.NewReader(""), io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "notes.html"))
	if err != nil {
		t.Fatal(err)
	}
	assertStringContains(t, string(data), "<title>Notes</title>")
}

func TestRunPropagatesOutputErrors(t *testing.T) {
	for _, args := range [][]string{
		{"--version"},
		{"--list-themes"},
		{"--list-highlight-styles"},
		{"-"},
	} {
		err := run(args, strings.NewReader("# Notes"), failingWriter{}, io.Discard)
		if !errors.Is(err, io.ErrClosedPipe) {
			t.Fatalf("run(%v) returned %v, want io.ErrClosedPipe", args, err)
		}
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

func TestRunAcceptsDashPrefixedFilename(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("-notes.md", []byte("# Notes"), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	if err := run([]string{"-o", "-", "--", "-notes.md"}, strings.NewReader(""), &stdout, io.Discard); err != nil {
		t.Fatal(err)
	}
	assertStringContains(t, stdout.String(), "<title>Notes</title>")
}

func TestRunProtectsRedirectedStdin(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notes.md")
	if err := os.WriteFile(path, []byte("# Original"), 0o600); err != nil {
		t.Fatal(err)
	}
	input, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	err = run([]string{"-", "-o", path, "--force"}, input, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "input file") {
		t.Fatalf("expected input collision error, got %v", err)
	}
}
