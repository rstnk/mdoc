package convert

import (
	"bytes"
	"strings"
	"testing"

	"mdoc/internal/theme"
)

func TestMarkdownToHTMLRendersSelfContainedDocument(t *testing.T) {
	selected, err := theme.Get("light")
	if err != nil {
		t.Fatal(err)
	}

	got, err := MarkdownToHTML([]byte("# Notes\n\nHello, **world**.\n"), Options{
		SourceName: "notes.md",
		Theme:      selected,
	})
	if err != nil {
		t.Fatal(err)
	}

	assertContains(t, got, "<!doctype html>")
	assertContains(t, got, "<title>Notes</title>")
	assertContains(t, got, "<style>")
	assertContains(t, got, "data-theme=\"light\"")
	assertContains(t, got, "<strong>world</strong>")
}

func TestMarkdownToHTMLSupportsGitHubFlavoredMarkdown(t *testing.T) {
	got, err := MarkdownToHTML([]byte(strings.Join([]string{
		"# Tasks",
		"",
		"- [x] write tests",
		"",
		"| A | B |",
		"| - | - |",
		"| 1 | 2 |",
		"",
		"~~done~~",
	}, "\n")), Options{})
	if err != nil {
		t.Fatal(err)
	}

	assertContains(t, got, `type="checkbox"`)
	assertContains(t, got, "<table>")
	assertContains(t, got, "<del>done</del>")
}

func TestMarkdownToHTMLHighlightsFencedCodeByDefault(t *testing.T) {
	got, err := MarkdownToHTML([]byte("```go\nfmt.Println(\"hi\")\n```\n"), Options{})
	if err != nil {
		t.Fatal(err)
	}

	assertContains(t, got, `style=`)
	assertContains(t, got, `<span`)
	assertContains(t, got, `fmt`)
}

func TestMarkdownToHTMLCanDisableSyntaxHighlighting(t *testing.T) {
	got, err := MarkdownToHTML([]byte("```go\nfmt.Println(\"hi\")\n```\n"), Options{
		DisableHighlight: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	assertContains(t, got, `<pre><code class="language-go">`)
	assertNotContains(t, got, `data-lang="go"`)
}

func TestMarkdownToHTMLRejectsUnknownHighlightStyle(t *testing.T) {
	_, err := MarkdownToHTML([]byte("```go\nfmt.Println(\"hi\")\n```\n"), Options{
		HighlightStyle: "missing-style",
	})
	if err == nil {
		t.Fatal("expected error for unknown highlight style")
	}
	assertErrorContains(t, err, `unknown highlight style "missing-style"`)
	assertErrorContains(t, err, "available highlight styles:")
}

func TestMarkdownToHTMLDoesNotRenderRawHTML(t *testing.T) {
	got, err := MarkdownToHTML([]byte("# Safe\n\n<script>alert('x')</script>\n\n<a href=\"javascript:alert(1)\">bad</a>\n"), Options{})
	if err != nil {
		t.Fatal(err)
	}

	assertNotContains(t, got, "<script>")
	assertNotContains(t, got, "javascript:alert")
}

func TestMarkdownToHTMLFallsBackToSourceNameForTitle(t *testing.T) {
	got, err := MarkdownToHTML([]byte("No heading here."), Options{SourceName: "field-notes.md"})
	if err != nil {
		t.Fatal(err)
	}

	assertContains(t, got, "<title>field-notes</title>")
}

func TestMarkdownToHTMLIgnoresHeadingLikeTextInsideCodeFence(t *testing.T) {
	got, err := MarkdownToHTML([]byte("```python\n# not a real heading\nprint(1)\n```\n"), Options{
		SourceName: "script.md",
	})
	if err != nil {
		t.Fatal(err)
	}

	assertContains(t, got, "<title>script</title>")
}

func TestMarkdownToHTMLSupportsSetextHeadingAsTitle(t *testing.T) {
	got, err := MarkdownToHTML([]byte("Notes\n=====\n\nHello.\n"), Options{})
	if err != nil {
		t.Fatal(err)
	}

	assertContains(t, got, "<title>Notes</title>")
}

func assertContains(t *testing.T, got []byte, want string) {
	t.Helper()
	if !bytes.Contains(got, []byte(want)) {
		t.Fatalf("expected output to contain %q\n%s", want, got)
	}
}

func assertNotContains(t *testing.T, got []byte, want string) {
	t.Helper()
	if bytes.Contains(got, []byte(want)) {
		t.Fatalf("expected output not to contain %q\n%s", want, got)
	}
}

func assertErrorContains(t *testing.T, err error, want string) {
	t.Helper()
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("expected error %q to contain %q", err, want)
	}
}

func TestMarkdownToHTMLIgnoresNestedHeadingTitles(t *testing.T) {
	for _, source := range []string{
		"> # Quoted heading\n\n# Actual title\n",
		"- # List heading\n\n# Actual title\n",
	} {
		got, err := MarkdownToHTML([]byte(source), Options{})
		if err != nil {
			t.Fatal(err)
		}
		assertContains(t, got, "<title>Actual title</title>")
	}
}

func TestMarkdownToHTMLUsesFilenameWhenOnlyNestedHeadings(t *testing.T) {
	got, err := MarkdownToHTML([]byte("> # Quoted heading\n"), Options{SourceName: "notes.md"})
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, got, "<title>notes</title>")
}

func TestMarkdownToHTMLExplicitTitleTakesPrecedence(t *testing.T) {
	got, err := MarkdownToHTML([]byte("# Actual title\n"), Options{Title: "Custom & title"})
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, got, "<title>Custom &amp; title</title>")
}
