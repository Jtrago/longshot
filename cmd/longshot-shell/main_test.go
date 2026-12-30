package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"
)

func run(t *testing.T, env Env, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	env.Stdout, env.Stderr = &out, &errb
	code := Run(args, env)
	return code, out.String(), errb.String()
}

func TestVersionAndHelp(t *testing.T) {
	code, out, _ := run(t, Env{}, "--version")
	if code != 0 || !strings.HasPrefix(out, "longshot-shell 0.1.0 (public preview") {
		t.Fatalf("version: %d %q", code, out)
	}
	code, _, errs := run(t, Env{}, "--help")
	if code != 0 || !strings.Contains(errs, "--no-color") || !strings.Contains(errs, "sample data only") {
		t.Fatalf("help: %d %q", code, errs)
	}
}

func TestDemoOnce(t *testing.T) {
	code, out, _ := run(t, Env{}, "--demo", "--once")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	for _, want := range []string{"██╗      ██████╗ ███╗   ██╗", "Polymarket × Kalshi Terminal Watcher", "VOL24H", "POLY", "KALSHI", "PREVIEW EDITION"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q\n%s", want, out)
		}
	}
	if strings.Contains(out, "\x1b[") {
		t.Fatal("non-tty must be colorless")
	}
}

func TestCompactNoColorFits80(t *testing.T) {
	code, out, _ := run(t, Env{Width: 200}, "--demo", "--once", "--compact", "--no-color")
	if code != 0 {
		t.Fatal(code)
	}
	if strings.Contains(out, "██████╗") || !strings.Contains(out, "█   █▀█ █▄▀ █▀▀") {
		t.Fatal("compact banner expected")
	}
	for _, l := range strings.Split(out, "\n") {
		if n := utf8.RuneCountInString(l); n > 80 {
			t.Errorf("line %d cols: %q", n, l)
		}
	}
}

func TestColorRules(t *testing.T) {
	_, out, _ := run(t, Env{}, "--demo", "--once", "--color")
	if !strings.Contains(out, "\x1b[38;2;0;229;255m") {
		t.Fatal("expected cyan gradient start with --color")
	}
	tty := Env{IsTTY: true, Getenv: func(k string) string {
		if k == "NO_COLOR" {
			return "1"
		}
		return ""
	}}
	if _, out, _ = run(t, tty, "--demo", "--once"); strings.Contains(out, "\x1b[") {
		t.Fatal("NO_COLOR must disable color")
	}
	if _, out, _ = run(t, Env{IsTTY: true}, "--demo", "--once"); !strings.Contains(out, "\x1b[") {
		t.Fatal("tty should colorize")
	}
	if _, out, _ = run(t, Env{IsTTY: true}, "--demo", "--once", "--no-color"); strings.Contains(out, "\x1b[") {
		t.Fatal("--no-color must disable color")
	}
	if _, out, _ = run(t, Env{}, "--demo", "--once", "--no-banner"); strings.Contains(out, "█▀█") || strings.Contains(out, "██████╗") {
		t.Fatal("--no-banner must hide banner")
	}
}

func TestDemoJSON(t *testing.T) {
	code, out, _ := run(t, Env{}, "--demo", "--json")
	if code != 0 {
		t.Fatal(code)
	}
	var r struct {
		Preview bool `json:"preview"`
		Markets []struct {
			ID       string  `json:"id"`
			Venue    string  `json:"venue"`
			YesPrice float64 `json:"yes_price"`
		} `json:"markets"`
	}
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if !r.Preview || len(r.Markets) != 10 {
		t.Fatalf("preview=%v markets=%d", r.Preview, len(r.Markets))
	}
	code, out, _ = run(t, Env{}, "--json", "--venue", "kalshi", "--limit", "2", "--query", "fed")
	json.Unmarshal([]byte(out), &r)
	if code != 0 || len(r.Markets) != 1 || r.Markets[0].Venue != "KALSHI" {
		t.Fatalf("filters: %d %+v", code, r.Markets)
	}
	_, out, _ = run(t, Env{}, "--json", "--query", "zzzz")
	if !strings.Contains(out, `"markets": []`) {
		t.Fatalf("empty result should be []: %s", out)
	}
}

func TestBadInput(t *testing.T) {
	for _, args := range [][]string{{"--venue", "x"}, {"--limit", "-1"}, {"--nope"}, {"stray"}} {
		if code, _, _ := run(t, Env{}, args...); code != 2 {
			t.Errorf("%v: exit %d", args, code)
		}
	}
}
