package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"mdoc/internal/convert"
	"mdoc/internal/highlight"
	"mdoc/internal/theme"
)

var version = "dev"

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("mdoc", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var output string
	var themeName string
	var title string
	var highlightStyle string
	var listHighlightStyles bool
	var listThemes bool
	var noHighlight bool
	var showVersion bool

	fs.StringVar(&output, "o", "", "output HTML file")
	fs.StringVar(&themeName, "theme", theme.Default().Name, "theme name")
	fs.StringVar(&title, "title", "", "document title")
	fs.StringVar(&highlightStyle, "highlight-style", "", "syntax highlighting style")
	fs.BoolVar(&listHighlightStyles, "list-highlight-styles", false, "list available syntax highlighting styles")
	fs.BoolVar(&listThemes, "list-themes", false, "list available themes")
	fs.BoolVar(&noHighlight, "no-highlight", false, "disable syntax highlighting")
	fs.BoolVar(&showVersion, "version", false, "print version")

	if err := fs.Parse(normalizeArgs(args)); err != nil {
		return err
	}

	if showVersion {
		fmt.Fprintf(stdout, "mdoc %s\n", version)
		return nil
	}
	if listThemes {
		for _, name := range theme.Names() {
			fmt.Fprintln(stdout, name)
		}
		return nil
	}
	if listHighlightStyles {
		for _, name := range highlight.StyleNames() {
			fmt.Fprintln(stdout, name)
		}
		return nil
	}

	if fs.NArg() != 1 {
		return fmt.Errorf("usage: mdoc [options] input.md")
	}

	input := fs.Arg(0)
	selected, err := theme.Get(themeName)
	if err != nil {
		return err
	}

	source, err := os.ReadFile(input)
	if err != nil {
		return fmt.Errorf("reading %s: %w", input, err)
	}

	rendered, err := convert.MarkdownToHTML(source, convert.Options{
		SourceName:       input,
		Title:            title,
		Theme:            selected,
		DisableHighlight: noHighlight,
		HighlightStyle:   highlightStyle,
	})
	if err != nil {
		return err
	}

	if output == "" {
		output = defaultOutputPath(input)
	}
	if output == "-" {
		_, err := stdout.Write(rendered)
		return err
	}
	if err := os.WriteFile(output, rendered, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", output, err)
	}
	return nil
}

func defaultOutputPath(input string) string {
	ext := filepath.Ext(input)
	if ext == "" {
		return input + ".html"
	}
	return strings.TrimSuffix(input, ext) + ".html"
}

func normalizeArgs(args []string) []string {
	var flags []string
	var positionals []string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positionals = append(positionals, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(arg, "-") || arg == "-" {
			positionals = append(positionals, arg)
			continue
		}

		flags = append(flags, arg)
		if flagNeedsValue(arg) && !strings.Contains(arg, "=") && i+1 < len(args) {
			i++
			flags = append(flags, args[i])
		}
	}

	return append(flags, positionals...)
}

func flagNeedsValue(arg string) bool {
	switch arg {
	case "-o", "--o", "-theme", "--theme", "-title", "--title", "-highlight-style", "--highlight-style":
		return true
	default:
		return false
	}
}
