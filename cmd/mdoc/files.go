package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// readInput records the identity of the opened input file so the output cannot
// accidentally overwrite it through an alternate path or link.
func readInput(path string, stdin io.Reader) ([]byte, os.FileInfo, error) {
	if path == "-" {
		data, err := io.ReadAll(stdin)
		if err != nil {
			return nil, nil, fmt.Errorf("reading stdin: %w", err)
		}
		// When stdin was redirected from a regular file, protect it too.
		if f, ok := stdin.(*os.File); ok {
			if info, err := f.Stat(); err == nil && info.Mode().IsRegular() {
				return data, info, nil
			}
		}
		return data, nil, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("reading %s: %w", path, err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, nil, fmt.Errorf("checking input %s: %w", path, err)
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, nil, fmt.Errorf("reading %s: %w", path, err)
	}
	return data, info, nil
}

func checkOutput(path string, source os.FileInfo, force bool) error {
	info, err := os.Stat(path)
	if err == nil && source != nil && os.SameFile(source, info) {
		return fmt.Errorf("output %s is the input file; refusing to overwrite it", path)
	}
	info, err = os.Lstat(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return nil
	case err != nil:
		return fmt.Errorf("checking output %s: %w", path, err)
	case !info.Mode().IsRegular():
		return fmt.Errorf("output %s is not a regular file; refusing to replace it", path)
	case !force:
		return fmt.Errorf("output %s already exists; use --force to replace it", path)
	default:
		return nil
	}
}

// writeOutput publishes a complete file only after writing and closing it.
// Without --force, linking the temporary file into place also prevents races
// from clobbering an output that appears between the check and publication.
func writeOutput(path string, data []byte, source os.FileInfo, force bool) error {
	if err := checkOutput(path, source, force); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".mdoc-*")
	if err != nil {
		return fmt.Errorf("creating temporary output: %w", err)
	}
	defer os.Remove(f.Name())
	defer f.Close()

	if _, err := f.Write(data); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	if err := f.Sync(); err != nil {
		return fmt.Errorf("syncing %s: %w", path, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("closing %s: %w", path, err)
	}
	if err := checkOutput(path, source, force); err != nil {
		return err
	}
	if force {
		err = os.Rename(f.Name(), path)
	} else {
		err = os.Link(f.Name(), path)
	}
	if errors.Is(err, os.ErrExist) && !force {
		return fmt.Errorf("output %s already exists; use --force to replace it", path)
	}
	if err != nil {
		return fmt.Errorf("publishing %s: %w", path, err)
	}
	return nil
}
