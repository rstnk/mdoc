package main

import (
	"errors"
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
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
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
	var force bool
	var embedImages bool

	fs.StringVar(&output, "o", "", "output HTML file (use - for stdout)")
	fs.StringVar(&themeName, "theme", theme.Default().Name, "theme name")
	fs.StringVar(&title, "title", "", "document title")
	fs.StringVar(&highlightStyle, "highlight-style", "", "syntax highlighting style")
	fs.BoolVar(&listHighlightStyles, "list-highlight-styles", false, "list available syntax highlighting styles")
	fs.BoolVar(&listThemes, "list-themes", false, "list available themes")
	fs.BoolVar(&noHighlight, "no-highlight", false, "disable syntax highlighting")
	fs.BoolVar(&showVersion, "version", false, "print version")
	fs.BoolVar(&force, "force", false, "replace an existing output file")
	fs.BoolVar(&embedImages, "embed-images", false, "embed relative local images (trusted Markdown only)")

	if err := fs.Parse(normalizeArgs(args)); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	if showVersion {
		_, err := fmt.Fprintf(stdout, "mdoc %s\n", version)
		return err
	}
	if listThemes {
		for _, name := range theme.Names() {
			if _, err := fmt.Fprintln(stdout, name); err != nil {
				return err
			}
		}
		return nil
	}
	if listHighlightStyles {
		for _, name := range highlight.StyleNames() {
			if _, err := fmt.Fprintln(stdout, name); err != nil {
				return err
			}
		}
		return nil
	}

	if fs.NArg() != 1 {
		return fmt.Errorf("usage: mdoc [options] input.md (or - for stdin)")
	}

	input := fs.Arg(0)
	selected, err := theme.Get(themeName)
	if err != nil {
		return err
	}

	source, sourceInfo, err := readInput(input, stdin)
	if err != nil {
		return err
	}
	sourceName := input
	if input == "-" {
		sourceName = ""
	}

	rendered, err := convert.MarkdownToHTML(source, convert.Options{
		SourceName:       sourceName,
		Title:            title,
		Theme:            selected,
		DisableHighlight: noHighlight,
		HighlightStyle:   highlightStyle,
		EmbedImages:      embedImages,
	})
	if err != nil {
		return err
	}

	if output == "" {
		if input == "-" {
			output = "-"
		} else {
			output = defaultOutputPath(input)
		}
	}
	if output == "-" {
		_, err := stdout.Write(rendered)
		return err
	}
	return writeOutput(output, rendered, sourceInfo, force)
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
			flags = append(flags, "--")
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
