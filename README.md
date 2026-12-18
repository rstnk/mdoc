# mdoc

![AI-Driven Development](https://img.shields.io/badge/AI%20Driven-Development-cccccc)

`mdoc` converts one Markdown file into one light, self-contained HTML file.

## Usage

Flags can be placed before or after the input path.

```sh
mdoc notes.md
mdoc notes.md -o -  # stdout 
mdoc notes.md -o notes.html
mdoc notes.md --force  # replace an existing output file
mdoc notes.md --embed-images
cat notes.md | mdoc -
cat notes.md | mdoc - -o notes.html
mdoc notes.md --title "Field Notes"
mdoc notes.md --theme dark --highlight-style dracula
mdoc notes.md --no-highlight
mdoc --version
mdoc --help
mdoc --list-themes
mdoc --list-highlight-styles
```

The output embeds its CSS and does not need external stylesheets, JavaScript, or a server.

By default, file input writes an adjacent `.html` file, while `-` reads stdin and writes to stdout unless `-o` is specified. Existing output files are protected unless `--force` is supplied. An input file cannot be overwritten, even with `--force`. Output files are published from a temporary file in the destination directory (owner-readable/writable by default); new files are published without overwriting an existing path (the destination filesystem must support hard links).

### Images

By default, image URLs are preserved. Use `--embed-images` to embed relative local PNG, JPEG, GIF, and WebP images as data URLs. Paths are resolved relative to the Markdown file, or the current directory when reading stdin. Missing, unsupported, or oversized local images (over 10 MiB each) produce an error. Remote and root-relative URLs are kept as-is, so they may still require external resources.

Only use `--embed-images` with trusted Markdown: referenced local images, including paths outside the document directory, may be included in the generated HTML.

## Markdown

GitHub-flavored markdown basics is supported, including tables, task lists, strikethrough, and automatic heading IDs.

Fenced code blocks are syntax highlighted by default when they include a language label.

## Themes

Available themes are:

- `light`
- `dark`
- `paper`

<img width="2081" height="983" alt="light" src="https://github.com/user-attachments/assets/4ca02eca-0c2a-46b6-b986-c66162ee9b23" />

<img width="2081" height="983" alt="dark" src="https://github.com/user-attachments/assets/906221a7-282a-483c-95d4-735bcad90f1c" />

<img width="2081" height="983" alt="paper" src="https://github.com/user-attachments/assets/dc8e44a1-7914-4b70-847e-c4242f9f877e" />

---

## Development

```bash
make help
make run ARGS="notes.md --theme dark"
make test
make lint
make fmt
make modernize
make build
make build VERSION=0.1.0
make install
make clean
```

`make install` builds `mdoc`, copies it to `~/.local/bin/mdoc`, then removes the local `bin/` build directory.

By default, builds use `git describe --tags --always --dirty` for the version when Git history is available, and fall back to `dev` otherwise.
Override it explicitly with `VERSION`:

```bash
make build VERSION=0.1.0
./bin/mdoc --version

make install VERSION=0.1.0
mdoc --version
```

For release tracking, use Git tags:

```bash
git tag v0.1.0
make build
./bin/mdoc --version
```

After future commits, `mdoc --version` will include the nearest tag plus commit information. If tracked files have uncommitted changes, the version includes `-dirty`.

To try the CLI from source without installing it:

```bash
go run ./cmd/mdoc README.md -o ./readme.html
```
