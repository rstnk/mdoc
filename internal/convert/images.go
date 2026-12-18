package convert

import (
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/yuin/goldmark/ast"
)

const maxImageBytes = 10 << 20

// embedImages rewrites only relative local Markdown image destinations.
// Remote URLs, data URLs, and root-relative URLs remain untouched. Local file
// access is deliberately opt-in because the Markdown may be untrusted.
func embedImages(doc ast.Node, dir string) error {
	cache := make(map[string][]byte)
	return ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		img, ok := n.(*ast.Image)
		if !entering || !ok {
			return ast.WalkContinue, nil
		}
		u, err := url.Parse(string(img.Destination))
		if err != nil {
			return ast.WalkStop, fmt.Errorf("invalid image URL %q: %w", img.Destination, err)
		}
		if u.IsAbs() || u.Host != "" || u.Path == "" || strings.HasPrefix(u.Path, "/") || filepath.IsAbs(u.Path) || filepath.VolumeName(u.Path) != "" {
			return ast.WalkContinue, nil
		}
		path := filepath.Join(dir, filepath.FromSlash(u.Path))
		data, ok := cache[path]
		if !ok {
			data, err = imageDataURL(path)
			if err != nil {
				return ast.WalkStop, fmt.Errorf("embedding image %q: %w", img.Destination, err)
			}
			cache[path] = data
		}
		img.Destination = data
		return ast.WalkContinue, nil
	})
}

func imageDataURL(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("not a regular file")
	}
	if info.Size() > maxImageBytes {
		return nil, fmt.Errorf("image exceeds 10 MiB limit")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxImageBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxImageBytes {
		return nil, fmt.Errorf("image exceeds 10 MiB limit")
	}
	mime := http.DetectContentType(data)
	switch mime {
	case "image/png", "image/jpeg", "image/gif", "image/webp":
		return []byte("data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)), nil
	default:
		return nil, fmt.Errorf("unsupported image type %s (use PNG, JPEG, GIF or WebP)", mime)
	}
}
