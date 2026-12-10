package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestReadIgnoreFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ignore.txt")

	err := os.WriteFile(path, []byte(" # comment\r\n  htey \r\n\r\nteh"), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	got, err := readIgnoreFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if want := []string{"htey", "teh"}; !slices.Equal(got, want) {
		t.Fatalf("readIgnoreFile() = %q, want %q", got, want)
	}
}

func TestReadIgnoreFileMissing(t *testing.T) {
	_, err := readIgnoreFile(filepath.Join(t.TempDir(), "missing.txt"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("readIgnoreFile() error = %v, want not-exist error", err)
	}
}
