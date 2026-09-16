package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeLog(t *testing.T, name, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	return path
}

func TestParseTimestampLayouts(t *testing.T) {
	cases := []struct{ line, want string }{
		{"2024-05-01T10:00:00Z boot done\n", "2024-05-01T10:00:00Z"},
		{"2024-05-01 10:00:01 worker up\n", "2024-05-01T10:00:01Z"},
	}
	for _, tc := range cases {
		ts, rest, err := ParseTimestamp(tc.line)
		if err != nil {
			t.Fatalf("%q: %v", tc.line, err)
		}
		if got := ts.UTC().Format(time.RFC3339); got != tc.want {
			t.Errorf("%q: time %s, want %s", tc.line, got, tc.want)
		}
		if rest == "" {
			t.Errorf("%q: empty remainder", tc.line)
		}
	}
}

func TestParseTimestampMissing(t *testing.T) {
	_, rest, err := ParseTimestamp("just a line\n")
	if err == nil {
		t.Fatal("expected an error for a line without a timestamp")
	}
	if rest != "just a line" {
		t.Errorf("remainder %q", rest)
	}
}

func TestMergeEntriesOrdersByTime(t *testing.T) {
	base := time.Date(2024, 5, 1, 10, 0, 0, 0, time.UTC)
	groups := [][]Entry{
		{{Time: base.Add(2 * time.Second), Source: "b", Line: "third"}},
		{
			{Time: base, Source: "a", Line: "first"},
			{Time: base.Add(3 * time.Second), Source: "a", Line: "fourth"},
		},
	}
	merged := MergeEntries(groups)
	want := []string{"first", "third", "fourth"}
	if len(merged) != len(want) {
		t.Fatalf("got %d entries, want %d", len(merged), len(want))
	}
	for i, w := range want {
		if merged[i].Line != w {
			t.Errorf("position %d: %q, want %q", i, merged[i].Line, w)
		}
	}
}

func TestSourceScanInheritsTimestamp(t *testing.T) {
	path := writeLog(t, "app.log", "2024-05-01T10:00:00Z start\ncontinuation\n")
	src := &Source{Path: path}
	entries, err := src.Scan()
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("got %d entries, want 2", len(entries))
	}
	if !entries[1].Time.Equal(entries[0].Time) {
		t.Errorf("continuation stamp %v, want %v", entries[1].Time, entries[0].Time)
	}
}

func TestSourceScanResumes(t *testing.T) {
	path := writeLog(t, "app.log", "2024-05-01T10:00:00Z one\n")
	src := &Source{Path: path}
	if _, err := src.Scan(); err != nil {
		t.Fatalf("first scan: %v", err)
	}
	second, err := src.Scan()
	if err != nil {
		t.Fatalf("second scan: %v", err)
	}
	if len(second) != 0 {
		t.Fatalf("expected no new lines, got %d", len(second))
	}
}

func TestRunJSONOutput(t *testing.T) {
	a := writeLog(t, "a.log", "2024-05-01T10:00:02Z second\n")
	b := writeLog(t, "b.log", "2024-05-01T10:00:01Z first\n")
	var out, errOut bytes.Buffer
	if err := run([]string{"--format", "json", a, b}, &out, &errOut); err != nil {
		t.Fatalf("run: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d lines: %q", len(lines), out.String())
	}
	if !strings.Contains(lines[0], "first") || !strings.Contains(lines[1], "second") {
		t.Errorf("unexpected order: %q", lines)
	}
}

func TestRunRejectsUnknownFormat(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := run([]string{"--format", "yaml", "x.log"}, &out, &errOut); err == nil {
		t.Fatal("expected an error for an unknown format")
	}
}
