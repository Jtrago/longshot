package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"unicode/utf8"

	"longshot-shell/internal/banner"
	"longshot-shell/internal/render"
	"longshot-shell/internal/sample"
)

var version = "0.1.0"

// Env abstracts the process environment for testing.
type Env struct {
	Stdout, Stderr io.Writer
	Getenv         func(string) string
	IsTTY          bool
	Width          int
}

// DefaultEnv builds an Env from the real process.
func DefaultEnv() Env {
	st, err := os.Stdout.Stat()
	return Env{
		Stdout: os.Stdout, Stderr: os.Stderr, Getenv: os.Getenv,
		IsTTY: err == nil && st.Mode()&os.ModeCharDevice != 0,
	}
}

// Run executes the preview CLI and returns the exit code.
func Run(args []string, env Env) int {
	if env.Getenv == nil {
		env.Getenv = func(string) string { return "" }
	}
	var (
		demo, once, asJSON, compact, noColor, color, noBanner, showVersion bool
		venue, query                                                       string
		limit, width                                                       int
	)
	fs := flag.NewFlagSet("longshot-shell", flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	fs.BoolVar(&demo, "demo", false, "show sample markets (this edition always does)")
	fs.BoolVar(&once, "once", false, "print banner and table once (default behaviour)")
	fs.BoolVar(&asJSON, "json", false, "print the sample markets as JSON")
	fs.BoolVar(&compact, "compact", false, "compact banner and an 80-column table")
	fs.BoolVar(&noColor, "no-color", false, "disable ANSI colors (NO_COLOR is also respected)")
	fs.BoolVar(&color, "color", false, "force ANSI colors even when not on a terminal")
	fs.BoolVar(&noBanner, "no-banner", false, "do not print the ASCII banner")
	fs.StringVar(&venue, "venue", "all", "filter sample rows: all, poly or kalshi")
	fs.StringVar(&query, "query", "", "filter sample rows by words in the title")
	fs.IntVar(&limit, "limit", 0, "show at most N rows")
	fs.IntVar(&width, "width", 0, "override terminal width (columns)")
	fs.BoolVar(&showVersion, "version", false, "print version and exit")
	fs.Usage = func() {
		fmt.Fprintf(env.Stderr, "Longshot %s — public preview of Longshot (Polymarket × Kalshi terminal watcher)\n\n", version)
		fmt.Fprintln(env.Stderr, "Usage: longshot-shell [flags]\n\nThis edition renders the banner and market table with built-in sample data only.\n\nFlags:")
		fs.VisitAll(func(f *flag.Flag) {
			name, usage := flag.UnquoteUsage(f)
			left := "  --" + f.Name
			if name != "" {
				left += " " + name
			}
			def := ""
			if f.DefValue != "" && f.DefValue != "0" && f.DefValue != "false" {
				def = " (default " + f.DefValue + ")"
			}
			fmt.Fprintf(env.Stderr, "%-22s %s%s\n", left, usage, def)
		})
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(env.Stderr, "longshot-shell: unexpected argument %q\n", fs.Arg(0))
		return 2
	}
	if showVersion {
		fmt.Fprintf(env.Stdout, "longshot-shell %s (public preview, %s %s/%s)\n", version, runtime.Version(), runtime.GOOS, runtime.GOARCH)
		return 0
	}
	_ = demo
	_ = once

	v := ""
	switch strings.ToLower(venue) {
	case "all", "":
		v = "ALL"
	case "poly", "polymarket":
		v = "POLY"
	case "kalshi":
		v = "KALSHI"
	default:
		fmt.Fprintf(env.Stderr, "longshot-shell: invalid --venue %q (use all, poly or kalshi)\n", venue)
		return 2
	}
	if limit < 0 {
		fmt.Fprintln(env.Stderr, "longshot-shell: --limit must be >= 0")
		return 2
	}
	rows := sample.Filter(sample.Markets(), v, query, limit)

	if asJSON {
		out := struct {
			Preview bool            `json:"preview"`
			Note    string          `json:"note"`
			Markets []sample.Market `json:"markets"`
		}{true, "sample data from the public preview edition; not real quotes", rows}
		if out.Markets == nil {
			out.Markets = []sample.Market{}
		}
		enc := json.NewEncoder(env.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(out); err != nil {
			fmt.Fprintf(env.Stderr, "longshot-shell: %v\n", err)
			return 1
		}
		return 0
	}

	w := width
	if w <= 0 {
		w = env.Width
	}
	if w <= 0 {
		if n, err := strconv.Atoi(env.Getenv("COLUMNS")); err == nil && n > 0 {
			w = n
		}
	}
	if w <= 0 {
		w = 100
	}
	if compact && w > 80 {
		w = 80
	}
	useColor := banner.ColorEnabled(noColor, color, env.IsTTY, env.Getenv)

	var lines []string
	if !noBanner {
		lines = append(lines, banner.Lines(banner.Options{
			Compact: banner.UseCompact(compact, w), Color: useColor,
		})...)
		lines = append(lines, "")
	}
	lines = append(lines, fmt.Sprintf(" PREVIEW · sample data · venue: %s · %d rows", v, len(rows)))
	lines = append(lines, render.Table(rows, w, useColor)...)
	if len(rows) == 0 {
		lines = append(lines, "  no sample rows match")
	}
	lines = append(lines, "", " PREVIEW EDITION — fictional sample markets; live features are not included")
	for i, l := range lines {
		if utf8.RuneCountInString(banner.StripANSI(l)) > w {
			lines[i] = clip(l, w)
		}
	}
	fmt.Fprintln(env.Stdout, strings.Join(lines, "\n"))
	return 0
}

// clip cuts a possibly colored line to w visible columns.
func clip(s string, w int) string {
	var sb strings.Builder
	vis := 0
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		if rs[i] == 0x1b && i+1 < len(rs) && rs[i+1] == '[' {
			j := i + 2
			for j < len(rs) && !(rs[j] >= 0x40 && rs[j] <= 0x7e) {
				j++
			}
			if j < len(rs) {
				sb.WriteString(string(rs[i : j+1]))
				i = j
				continue
			}
		}
		if vis >= w {
			sb.WriteString("\x1b[0m")
			break
		}
		sb.WriteRune(rs[i])
		vis++
	}
	return sb.String()
}
