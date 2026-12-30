package banner

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestFullBanner(t *testing.T) {
	lines := Lines(Options{})
	if len(lines) != 7 {
		t.Fatalf("full banner: want 7 lines (6 art + subtitle), got %d", len(lines))
	}
	if !strings.Contains(strings.Join(lines, "\n"), "██████╗") {
		t.Fatal("full banner missing block art")
	}
	if lines[6] != Subtitle {
		t.Fatalf("subtitle = %q", lines[6])
	}
	if strings.Contains(Render(Options{}), "\x1b[") {
		t.Fatal("uncolored banner must not contain ANSI escapes")
	}
	if w := FullWidth(); w > FullMinWidth || w < 60 {
		t.Fatalf("full banner width %d out of expected range", w)
	}
	for i, l := range lines[:6] {
		if n := utf8.RuneCountInString(l); n > FullWidth() {
			t.Fatalf("line %d wider than FullWidth: %d", i, n)
		}
	}
}

func TestCompactBanner(t *testing.T) {
	lines := Lines(Options{Compact: true})
	if len(lines) != 3 {
		t.Fatalf("compact banner: want 3 lines, got %d", len(lines))
	}
	if CompactWidth() > 60 {
		t.Fatalf("compact art too wide: %d", CompactWidth())
	}
	for _, l := range lines {
		if n := utf8.RuneCountInString(l); n > 80 {
			t.Fatalf("compact line wider than 80 cols: %d", n)
		}
	}
	if !strings.Contains(lines[0], "█▀█") {
		t.Fatal("compact art missing")
	}
}

func TestUseCompact(t *testing.T) {
	cases := []struct {
		forced bool
		width  int
		want   bool
	}{
		{true, 200, true}, {false, 0, false}, {false, 75, true},
		{false, 76, false}, {false, 120, false}, {false, 40, true},
	}
	for _, c := range cases {
		if got := UseCompact(c.forced, c.width); got != c.want {
			t.Errorf("UseCompact(%v,%d)=%v want %v", c.forced, c.width, got, c.want)
		}
	}
}

func TestGradientColorAndStrip(t *testing.T) {
	out := Render(Options{Color: true})
	if !strings.Contains(out, "\x1b[38;2;") {
		t.Fatal("expected 24-bit color escapes")
	}
	if !strings.HasSuffix(strings.Split(strings.TrimRight(out, "\n"), "\n")[0], "\x1b[0m") {
		t.Fatal("colored lines must reset at end")
	}
	plain := Render(Options{})
	if StripANSI(out) != plain {
		t.Fatal("stripping ANSI from colored banner must equal plain banner")
	}
	r0, g0, b0 := Gradient(0)
	if r0 != 0 || g0 != 229 || b0 != 255 {
		t.Fatalf("gradient start should be cyan, got %d,%d,%d", r0, g0, b0)
	}
	r1, g1, b1 := Gradient(0.5)
	if r1 != 99 || g1 != 102 || b1 != 241 {
		t.Fatalf("gradient mid should be indigo, got %d,%d,%d", r1, g1, b1)
	}
	r2, g2, b2 := Gradient(1)
	if r2 != 232 || g2 != 62 || b2 != 214 {
		t.Fatalf("gradient end should be magenta, got %d,%d,%d", r2, g2, b2)
	}
	// clamped
	if a, _, _ := Gradient(-3); a != 0 {
		t.Fatal("gradient must clamp below 0")
	}
}

func TestColorEnabled(t *testing.T) {
	env := func(m map[string]string) func(string) string {
		return func(k string) string { return m[k] }
	}
	if !ColorEnabled(false, false, true, env(nil)) {
		t.Error("tty with no env should enable color")
	}
	if ColorEnabled(false, false, false, env(nil)) {
		t.Error("non-tty should disable color")
	}
	if ColorEnabled(true, false, true, env(nil)) {
		t.Error("--no-color must disable color")
	}
	if ColorEnabled(true, true, true, env(nil)) {
		t.Error("--no-color must beat --color")
	}
	if ColorEnabled(false, false, true, env(map[string]string{"NO_COLOR": "1"})) {
		t.Error("NO_COLOR must disable color")
	}
	if !ColorEnabled(false, false, true, env(map[string]string{"NO_COLOR": ""})) {
		t.Error("empty NO_COLOR is ignored")
	}
	if ColorEnabled(false, false, true, env(map[string]string{"TERM": "dumb"})) {
		t.Error("TERM=dumb must disable color")
	}
	if !ColorEnabled(false, true, false, env(map[string]string{"NO_COLOR": "1"})) {
		t.Error("--color forces color on")
	}
}
