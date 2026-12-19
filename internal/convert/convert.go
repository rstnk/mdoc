package convert

import (
	"bytes"
	"fmt"
	"html"
	"html/template"
	"path/filepath"
	"strings"

	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"

	"mdoc/internal/highlight"
	"mdoc/internal/theme"
)

type Options struct {
	SourceName       string
	Title            string
	Theme            theme.Theme
	DisableHighlight bool
	HighlightStyle   string
	EmbedImages      bool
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

	md := goldmark.New(
		goldmark.WithExtensions(extensions...),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	)
	doc := md.Parser().Parse(text.NewReader(markdown))
	if opts.EmbedImages {
		if err := embedImages(doc, filepath.Dir(opts.SourceName)); err != nil {
			return nil, err
		}
	}

	var body bytes.Buffer
	if err := md.Renderer().Render(&body, markdown, doc); err != nil {
		return nil, fmt.Errorf("rendering markdown: %w", err)
	}

	title := opts.Title
	if title == "" {
		title = inferTitle(doc, markdown, opts.SourceName)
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

// inferTitle uses the first top-level heading in the document, falling back
// to the source file name so headings inside code fences or quotes (which a
// text-based scan could mistake for titles) are never picked up.
func inferTitle(doc ast.Node, source []byte, sourceName string) string {
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		if h, ok := n.(*ast.Heading); ok && h.Level == 1 {
			heading := strings.TrimSpace(html.UnescapeString(string(headingText(h, source))))
			if heading != "" {
				return heading
			}
		}
	}
	if sourceName != "" {
		base := filepath.Base(sourceName)
		ext := filepath.Ext(base)
		return strings.TrimSuffix(base, ext)
	}
	return "Document"
}

func headingText(n ast.Node, source []byte) []byte {
	var buf bytes.Buffer
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		switch v := c.(type) {
		case *ast.Text:
			buf.Write(v.Segment.Value(source))
		case *ast.String:
			buf.Write(v.Value)
		default:
			buf.Write(headingText(c, source))
		}
	}
	return buf.Bytes()
}
