package theme

import (
	"fmt"
	"sort"
	"strings"
)

type Theme struct {
	Name           string
	Label          string
	HighlightStyle string
	CSS            string
}

var themes = map[string]Theme{
	"light": {
		Name:           "light",
		Label:          "Light",
		HighlightStyle: "github",
		CSS:            lightCSS,
	},
	"dark": {
		Name:           "dark",
		Label:          "Dark",
		HighlightStyle: "nord",
		CSS:            darkCSS,
	},
	"paper": {
		Name:           "paper",
		Label:          "Paper",
		HighlightStyle: "github",
		CSS:            paperCSS,
	},
}

func Default() Theme {
	return themes["light"]
}

func Get(name string) (Theme, error) {
	if name == "" {
		return Default(), nil
	}
	t, ok := themes[strings.ToLower(name)]
	if !ok {
		return Theme{}, fmt.Errorf("unknown theme %q; available themes: %s", name, strings.Join(Names(), ", "))
	}
	return t, nil
}

func Names() []string {
	names := make([]string, 0, len(themes))
	for name := range themes {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

const baseCSS = `
:root {
	--content-width: 980px;
	--page-padding: 2rem;
	--text-size: 15px;
	--line-height: 1.45;
	--font-heading: var(--font-body);
}
*, *::before, *::after { box-sizing: border-box; }
html { color-scheme: var(--color-scheme); }
body {
	margin: 0;
	background: var(--bg);
	color: var(--fg);
	font-family: var(--font-body);
	font-size: var(--text-size);
	line-height: var(--line-height);
}
.mdoc {
	width: min(var(--content-width), calc(100% - 2rem));
	margin: 0 auto;
	padding: var(--page-padding) 0;
}
h1, h2, h3, h4, h5, h6 {
	color: var(--heading);
	font-family: var(--font-heading);
	line-height: 1.2;
	margin: 2em 0 0.65em;
	letter-spacing: 0;
}
h1 { font-size: 1.75rem; margin-top: 0; }
h2 { font-size: 1.3rem; border-bottom: 1px solid var(--rule); padding-bottom: 0.28em; }
h3 { font-size: 1.1rem; }
p, ul, ol, blockquote, pre, table { margin: 0 0 0.8rem; }
a { color: var(--link); text-decoration-thickness: 0.08em; text-underline-offset: 0.18em; }
a:hover { color: var(--link-hover); }
hr { border: 0; border-top: 1px solid var(--rule); margin: 2rem 0; }
blockquote {
	border-left: 0.25rem solid var(--quote-border);
	color: var(--muted);
	margin-left: 0;
	padding: 0.1rem 0 0.1rem 1rem;
}
code, pre {
	font-family: var(--font-mono);
	font-size: 0.93em;
}
code {
	background: var(--code-bg);
	border: 1px solid var(--code-border);
	border-radius: 4px;
	padding: 0.12em 0.3em;
}
pre {
	background: var(--pre-bg);
	border: 1px solid var(--pre-border);
	border-radius: 6px;
	overflow-x: auto;
	padding: 1rem;
}
pre code {
	background: transparent;
	border: 0;
	padding: 0;
}
table {
	border-collapse: collapse;
	display: block;
	overflow-x: auto;
	width: 100%;
}
th, td {
	border: 1px solid var(--table-border);
	padding: 0.55rem 0.7rem;
}
th { background: var(--table-head); color: var(--heading); font-weight: 650; }
tr:nth-child(even) td { background: var(--table-stripe); }
img { display: block; height: auto; max-width: 100%; }
input[type="checkbox"] { margin-right: 0.45em; }
.mdoc-footer {
	border-top: 1px solid var(--rule);
	color: var(--muted);
	font-size: 0.85rem;
	margin-top: 3rem;
	padding-top: 1rem;
}
`

const printCSS = `
@media print {
	:root {
		--color-scheme: light;
		--bg: #ffffff;
		--fg: #000000;
		--heading: #000000;
		--muted: #333333;
		--rule: #bbbbbb;
		--link: #000000;
		--link-hover: #000000;
		--quote-border: #777777;
		--code-bg: #ffffff;
		--code-border: #bbbbbb;
		--pre-bg: #ffffff;
		--pre-border: #bbbbbb;
		--table-border: #bbbbbb;
		--table-head: #eeeeee;
		--table-stripe: #f8f8f8;
	}
	.mdoc { width: auto; max-width: none; padding: 0; }
	pre, pre span, pre code { background: transparent !important; color: #000000 !important; }
	blockquote { color: #333333; }
}
`

const lightCSS = baseCSS + `
:root {
	--color-scheme: light;
	--bg: #ffffff;
	--fg: #1f2933;
	--heading: #111827;
	--muted: #52606d;
	--rule: #d9e2ec;
	--link: #0b7285;
	--link-hover: #095762;
	--quote-border: #9fb3c8;
	--code-bg: #f0f4f8;
	--code-border: #d9e2ec;
	--pre-bg: #f0f4f8;
	--pre-border: #d9e2ec;
	--table-border: #d9e2ec;
	--table-head: #f0f4f8;
	--table-stripe: #f7f9fb;
	--font-body: ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
	--font-mono: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}
` + printCSS

const darkCSS = baseCSS + `
:root {
	--color-scheme: dark;
	--bg: #121212;
	--fg: #e0e0e0;
	--heading: #fafafa;
	--muted: #a8a8a8;
	--rule: #333333;
	--link: #7ab7ff;
	--link-hover: #a8d2ff;
	--quote-border: #5c6670;
	--code-bg: #1e1e1e;
	--code-border: #333333;
	--pre-bg: #1a1a1a;
	--pre-border: #333333;
	--table-border: #333333;
	--table-head: #1f1f1f;
	--table-stripe: #171717;
	--font-body: ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
	--font-mono: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}
` + printCSS

const paperCSS = baseCSS + `
:root {
	--color-scheme: light;
	--bg: #faf9f5;
	--fg: #141413;
	--heading: #141413;
	--muted: #67665f;
	--rule: #d1cfc5;
	--link: #a34d32;
	--link-hover: #9f472c;
	--quote-border: #d97757;
	--code-bg: #f0eee6;
	--code-border: #e6e3da;
	--pre-bg: #f0eee6;
	--pre-border: #e6e3da;
	--table-border: #d1cfc5;
	--table-head: #f0eee6;
	--table-stripe: #ffffff;
	--font-body: Charter, "Bitstream Charter", "Sitka Text", Cambria, Georgia, serif;
	--font-mono: ui-monospace, "SF Mono", Menlo, Monaco, Consolas, monospace;
}
a {
	text-decoration-color: #e3dacc;
}
a:hover {
	text-decoration-color: var(--link);
}
blockquote {
	color: #3d3d3a;
	font-style: italic;
}
img {
	border-radius: 8px;
}
` + printCSS
