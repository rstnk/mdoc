package convert

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Tiny PNG fixture.
const testPNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAIAAACQd1PeAAAADElEQVR4nGP4z8AAAAMBAQDJ/pLvAAAAAElFTkSuQmCC"

func TestEmbedImages(t *testing.T) {
	dir := t.TempDir()
	data, err := base64.StdEncoding.DecodeString(testPNG)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "chart image.png"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	source := []byte("![Chart](chart%20image.png)\n\n![Remote](https://example.com/image.png)\n\n![Again][chart]\n\n[chart]: chart%20image.png")
	got, err := MarkdownToHTML(source, Options{SourceName: filepath.Join(dir, "notes.md"), EmbedImages: true})
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, got, `src="data:image/png;base64,`+testPNG+`"`)
	assertContains(t, got, `src="https://example.com/image.png"`)
	assertContains(t, got, `alt="Chart"`)
	if count := strings.Count(string(got), "data:image/png;base64,"); count != 2 {
		t.Fatalf("expected 2 embedded images, got %d", count)
	}
}

func TestImageEmbeddingIsOptIn(t *testing.T) {
	got, err := MarkdownToHTML([]byte("![Missing](missing.png)"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, got, `src="missing.png"`)
}

func TestEmbedImagesRejectsMissingAndUnsupportedFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "text.png"), []byte("not a picture"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "active.svg"), []byte("<svg xmlns=\"http://www.w3.org/2000/svg\"></svg>"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"missing.png", "text.png", "active.svg"} {
		_, err := MarkdownToHTML([]byte("![Image]("+path+")"), Options{SourceName: filepath.Join(dir, "notes.md"), EmbedImages: true})
		if err == nil || !strings.Contains(err.Error(), "embedding image") {
			t.Fatalf("expected embedding error for %s, got %v", path, err)
		}
	}
}

func TestEmbedImagesRejectsOversizedFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "large.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(maxImageBytes + 1); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	_, err = imageDataURL(path)
	if err == nil || !strings.Contains(err.Error(), "10 MiB") {
		t.Fatalf("expected size limit error, got %v", err)
	}
}

func TestEmbedImagesLeavesRemoteAndRootRelativeURLsAlone(t *testing.T) {
	got, err := MarkdownToHTML([]byte("![Root](/images/chart.png)\n\n![Remote](//example.com/image.png)"), Options{EmbedImages: true})
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, got, `src="/images/chart.png"`)
	assertContains(t, got, `src="//example.com/image.png"`)
}
