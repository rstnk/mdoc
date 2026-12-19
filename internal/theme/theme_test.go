package theme

import (
	"slices"
	"strings"
	"testing"
)

func TestGetDefaultTheme(t *testing.T) {
	got, err := Get("")
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "light" {
		t.Fatalf("default theme = %q, want light", got.Name)
	}
}

func TestNamesAreSorted(t *testing.T) {
	names := Names()
	if !slices.IsSorted(names) {
		t.Fatalf("theme names are not sorted: %v", names)
	}
	want := []string{"dark", "light", "paper"}
	if !slices.Equal(names, want) {
		t.Fatalf("theme names = %v, want %v", names, want)
	}
}

func TestDarkThemeUsesComfortableDarkPalette(t *testing.T) {
	dark, err := Get("dark")
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		"--bg: #121212",
		"--fg: #e0e0e0",
		"--heading: #fafafa",
	} {
		if !strings.Contains(dark.CSS, want) {
			t.Fatalf("dark theme CSS missing %q", want)
		}
	}
}

func TestThemeHighlightStyles(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{name: "light", want: "github"},
		{name: "paper", want: "github"},
		{name: "dark", want: "nord"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Get(tt.name)
			if err != nil {
				t.Fatal(err)
			}
			if got.HighlightStyle != tt.want {
				t.Fatalf("%s highlight style = %q, want %q", tt.name, got.HighlightStyle, tt.want)
			}
		})
	}
}

func TestGetUnknownTheme(t *testing.T) {
	_, err := Get("missing")
	if err == nil {
		t.Fatal("expected error for unknown theme")
	}
}

func TestPrintPaletteOverridesTheme(t *testing.T) {
	for _, name := range Names() {
		t.Run(name, func(t *testing.T) {
			selected, err := Get(name)
			if err != nil {
				t.Fatal(err)
			}
			_, print, ok := strings.Cut(selected.CSS, "@media print")
			if !ok {
				t.Fatal("missing print stylesheet")
			}
			for _, want := range []string{"--color-scheme: light", "--bg: #ffffff", "--heading: #000000", "--fg: #000000"} {
				if !strings.Contains(print, want) {
					t.Errorf("print stylesheet missing %q", want)
				}
			}
		})
	}
}
