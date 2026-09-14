package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

const usageText = `logtail [flags] file [file...]

Flags:
  -follow      keep polling the files for new lines
  -interval d  poll interval in follow mode (default 1s)
  -format f    output format: text or json (default "text")
`

type config struct {
	follow   bool
	interval time.Duration
	format   string
	paths    []string
}

type record struct {
	Time    string `json:"time"`
	Source  string `json:"source"`
	Message string `json:"message"`
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "logtail:", err)
		os.Exit(1)
	}
}

func parseFlags(args []string, stderr io.Writer) (*config, error) {
	cfg := &config{}
	fs := flag.NewFlagSet("logtail", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.BoolVar(&cfg.follow, "follow", false, "keep polling the files for new lines")
	fs.DurationVar(&cfg.interval, "interval", time.Second, "poll interval in follow mode")
	fs.StringVar(&cfg.format, "format", "text", "output format: text or json")
	fs.Usage = func() { fmt.Fprint(stderr, usageText) }
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if cfg.format != "text" && cfg.format != "json" {
		return nil, fmt.Errorf("unknown format %q", cfg.format)
	}
	if cfg.interval <= 0 {
		return nil, errors.New("interval must be positive")
	}
	cfg.paths = fs.Args()
	return cfg, nil
}

func run(args []string, stdout, stderr io.Writer) error {
	cfg, err := parseFlags(args, stderr)
	if err != nil {
		return err
	}
	if len(cfg.paths) == 0 {
		fmt.Fprint(stderr, usageText)
		return errors.New("no log files given")
	}
	sources := make([]*Source, len(cfg.paths))
	for i, path := range cfg.paths {
		sources[i] = &Source{Path: path}
	}
	for {
		groups := make([][]Entry, len(sources))
		for i, src := range sources {
			entries, err := src.Scan()
			if err != nil {
				return err
			}
			groups[i] = entries
		}
		if err := emit(stdout, MergeEntries(groups), cfg.format); err != nil {
			return err
		}
		if !cfg.follow {
			return nil
		}
		time.Sleep(cfg.interval)
	}
}

func emit(w io.Writer, entries []Entry, format string) error {
	if format == "json" {
		enc := json.NewEncoder(w)
		for _, e := range entries {
			if err := enc.Encode(record{Time: stamp(e.Time), Source: e.Source, Message: e.Line}); err != nil {
				return err
			}
		}
		return nil
	}
	for _, e := range entries {
		fmt.Fprintf(w, "%s %s %s\n", stamp(e.Time), e.Source, e.Line)
	}
	return nil
}

func stamp(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return t.Format(time.RFC3339)
}
