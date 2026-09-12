package main

import (
	"bufio"
	"errors"
	"io"
	"os"
	"strings"
	"time"
)

// Entry is a single log line with its parsed timestamp and origin.
type Entry struct {
	Time   time.Time
	Source string
	Line   string
}

// ErrNoTimestamp is returned when a line does not start with a known layout.
var ErrNoTimestamp = errors.New("no timestamp prefix")

// layouts are tried in order, zone-free forms after the RFC3339 pair.
var layouts = []string{
	time.RFC3339Nano,
	time.RFC3339,
	"2006-01-02T15:04:05.000",
	"2006-01-02T15:04:05",
	"2006-01-02 15:04:05.000",
	"2006-01-02 15:04:05",
}

// ParseTimestamp splits the leading timestamp off a log line. The returned
// string is the rest of the line with the timestamp and separator removed.
func ParseTimestamp(line string) (time.Time, string, error) {
	trimmed := strings.TrimRight(line, "\r\n")
	parts := strings.SplitN(trimmed, " ", 3)
	candidates := make([]string, 0, 2)
	if len(parts) > 0 && parts[0] != "" {
		candidates = append(candidates, parts[0])
	}
	if len(parts) > 1 {
		candidates = append(candidates, parts[0]+" "+parts[1])
	}
	for _, cand := range candidates {
		for _, layout := range layouts {
			ts, err := time.Parse(layout, cand)
			if err != nil {
				continue
			}
			rest := strings.TrimSpace(strings.TrimPrefix(trimmed, cand))
			return ts, rest, nil
		}
	}
	return time.Time{}, trimmed, ErrNoTimestamp
}

// Source tails one file and remembers how far it has read.
type Source struct {
	Path   string
	offset int64
	last   time.Time
}

// Scan reads every complete line added since the previous call. A partial
// trailing line is left for the next pass so follow mode never prints half a
// record. Lines without a timestamp inherit the previous line's stamp.
func (s *Source) Scan() ([]Entry, error) {
	f, err := os.Open(s.Path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if s.offset > 0 {
		if _, err := f.Seek(s.offset, io.SeekStart); err != nil {
			return nil, err
		}
	}
	reader := bufio.NewReader(f)
	var entries []Entry
	var consumed int64
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return entries, err
		}
		consumed += int64(len(line))
		ts, rest, perr := ParseTimestamp(line)
		if perr != nil {
			ts = s.last
		} else {
			s.last = ts
		}
		entries = append(entries, Entry{Time: ts, Source: s.Path, Line: rest})
	}
	s.offset += consumed
	return entries, nil
}
