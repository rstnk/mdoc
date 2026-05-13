package convert

import (
	"bytes"
	"fmt"
	"html"
	"html/template"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"

	"mdoc/internal/highlight"
	"mdoc/internal/theme"
)

type Options struct {
	SourceName       string
	Title            string
	Theme            theme.Theme
	DisableHighlight bool
	HighlightStyle   string
}

func MarkdownToHTML(markdown []byte, opts Options) ([]byte, error) {
	selected := opts.Theme
	if selected.Name == "" {
		selected = theme.Default()
	}

	extensions := []goldmark.Extender{
		extension.GFM,
	}
	if !opts.DisableHighlight {
		style := opts.HighlightStyle
		if style == "" {
			style = selected.HighlightStyle
		}
		if !highlight.StyleExists(style) {
			return nil, fmt.Errorf("unknown highlight style %q; available highlight styles: %s", style, strings.Join(highlight.StyleNames(), ", "))
		}
		extensions = append(extensions, highlighting.NewHighlighting(
			highlighting.WithStyle(style),
		))
	}

	var body bytes.Buffer
	md := goldmark.New(
		goldmark.WithExtensions(extensions...),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	)
	if err := md.Convert(markdown, &body); err != nil {
		return nil, fmt.Errorf("rendering markdown: %w", err)
	}

	title := opts.Title
	if title == "" {
		title = inferTitle(markdown, opts.SourceName)
	}

	data := documentData{
		Title:     title,
		ThemeName: selected.Name,
		CSS:       template.CSS(selected.CSS),
		Body:      template.HTML(body.String()),
	}

	var out bytes.Buffer
	if err := documentTemplate.Execute(&out, data); err != nil {
		return nil, fmt.Errorf("rendering document template: %w", err)
	}
	return out.Bytes(), nil
}

type documentData struct {
	Title     string
	ThemeName string
	CSS       template.CSS
	Body      template.HTML
}

var documentTemplate = template.Must(template.New("document").Parse(`<!doctype html>
<html lang="en" data-theme="{{ .ThemeName }}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="generator" content="mdoc">
<title>{{ .Title }}</title>
<style>
{{ .CSS }}
</style>
</head>
<body>
<main class="mdoc">
{{ .Body }}
<footer class="mdoc-footer"></footer>
</main>
</body>
</html>
`))

var headingRE = regexp.MustCompile(`(?m)^#\s+(.+?)\s*#*\s*$`)

func inferTitle(markdown []byte, sourceName string) string {
	match := headingRE.FindSubmatch(markdown)
	if len(match) == 2 {
		return html.UnescapeString(strings.TrimSpace(string(match[1])))
	}
	if sourceName != "" {
		base := filepath.Base(sourceName)
		ext := filepath.Ext(base)
		return strings.TrimSuffix(base, ext)
	}
	return "Document"
}
