package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSourceScanWaitsForNewline(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	if err := os.WriteFile(path, []byte("2024-05-01T10:00:00Z done\nhalf"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	src := &Source{Path: path}
	entries, err := src.Scan()
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("got %d entries, want 1", len(entries))
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := f.WriteString(" line\n"); err != nil {
		t.Fatalf("append: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	entries, err = src.Scan()
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(entries) != 1 || entries[0].Line != "half line" {
		t.Fatalf("got %+v", entries)
	}
}
