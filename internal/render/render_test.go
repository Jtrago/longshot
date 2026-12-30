package render

import (
	"strings"
	"testing"
	"unicode/utf8"

	"longshot-shell/internal/banner"
	"longshot-shell/internal/sample"
)

func TestHelpers(t *testing.T) {
	for in, want := range map[float64]string{0: "$0", 850: "$850", 12345: "$12.3K", 924000: "$924K", 1840000: "$1.84M"} {
		if got := Money(in); got != want {
			t.Errorf("Money(%v)=%q want %q", in, got, want)
		}
	}
	if Bar(0.5, 10) != "█████░░░░░" || Bar(2, 3) != "███" || Bar(-1, 3) != "░░░" {
		t.Error("Bar wrong")
	}
	if Fit("abcdef", 4) != "abc…" || Fit("ab", 4) != "ab  " {
		t.Error("Fit wrong")
	}
}

func TestTableFitsAllWidths(t *testing.T) {
	ms := sample.Markets()
	for _, w := range []int{48, 60, 72, 80, 100, 120} {
		for _, color := range []bool{false, true} {
			lines := Table(ms, w, color)
			if len(lines) != len(ms)+1 {
				t.Fatalf("line count %d", len(lines))
			}
			for _, l := range lines {
				if n := utf8.RuneCountInString(banner.StripANSI(l)); n > w {
					t.Errorf("width %d color=%v: line is %d wide: %q", w, color, n, l)
				}
			}
		}
	}
	joined := strings.Join(Table(ms, 80, false), "\n")
	for _, want := range []string{"VENUE", "SPRD", "VOL24H", "POLY", "KALSHI", "█████░░░░░", "+3.4%", "-3.6%"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(joined, "\x1b[") {
		t.Error("no-color table must be plain")
	}
	if !strings.Contains(strings.Join(Table(ms, 80, true), ""), "\x1b[") {
		t.Error("color table should contain escapes")
	}
}
