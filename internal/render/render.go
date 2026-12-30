// Package render draws the preview market table.
package render

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"longshot-shell/internal/sample"
)

// Money formats a dollar amount compactly: $1.84M, $924K, $12.3K, $850.
func Money(v float64) string {
	switch {
	case v >= 1e9:
		return fmt.Sprintf("$%.2fB", v/1e9)
	case v >= 1e6:
		return fmt.Sprintf("$%.2fM", v/1e6)
	case v >= 1e5:
		return fmt.Sprintf("$%.0fK", v/1e3)
	case v >= 1e3:
		return fmt.Sprintf("$%.1fK", v/1e3)
	case v > 0:
		return fmt.Sprintf("$%.0f", v)
	}
	return "$0"
}

// Bar renders a w-cell probability bar, e.g. █████░░░░░ for 0.5 at w=10.
func Bar(p float64, w int) string {
	if p < 0 {
		p = 0
	}
	if p > 1 {
		p = 1
	}
	n := int(p*float64(w) + 0.5)
	return strings.Repeat("█", n) + strings.Repeat("░", w-n)
}

// Fit truncates (with …) or right-pads s to exactly w runes.
func Fit(s string, w int) string {
	n := utf8.RuneCountInString(s)
	switch {
	case w <= 0:
		return ""
	case n == w:
		return s
	case n < w:
		return s + strings.Repeat(" ", w-n)
	case w == 1:
		return "…"
	}
	return string([]rune(s)[:w-1]) + "…"
}

func padLeft(s string, w int) string {
	if n := utf8.RuneCountInString(s); n < w {
		return strings.Repeat(" ", w-n) + s
	}
	return s
}

func paint(color bool, sgr, s string) string {
	if !color {
		return s
	}
	return "\x1b[" + sgr + "m" + s + "\x1b[0m"
}

const (
	sgrDim   = "38;2;120;128;145"
	sgrGreen = "38;2;74;222;128"
	sgrRed   = "38;2;248;113;113"
	sgrCyan  = "38;2;34;211;238"
	sgrPoly  = "1;38;2;255;255;255;48;2;79;70;229"
	sgrKal   = "1;38;2;10;10;10;48;2;45;212;191"
)

// Table renders a header and one line per market within width columns.
func Table(ms []sample.Market, width int, color bool) []string {
	bar, spread, vol := 10, true, true
	if width < 76 {
		bar = 5
	}
	if width < 64 {
		spread = false
	}
	if width < 52 {
		vol = false
	}
	fixed := 1 + 6 + 1 + (1 + bar + 1 + 5) + 1 + 7
	if spread {
		fixed += 6
	}
	if vol {
		fixed += 8
	}
	title := width - fixed - 1
	if title < 8 {
		title = 8
	}

	var h strings.Builder
	h.WriteString(" " + Fit("VENUE", 6) + " " + Fit("MARKET", title) + " " + Fit("YES", bar+6))
	if spread {
		h.WriteString(" " + padLeft("SPRD", 5))
	}
	if vol {
		h.WriteString(" " + padLeft("VOL24H", 7))
	}
	h.WriteString(" " + padLeft("Δ", 7))
	lines := []string{paint(color, sgrDim, h.String())}

	for _, m := range ms {
		var sb strings.Builder
		sb.WriteString(" ")
		badge := Fit(m.Venue, 6)
		if m.Venue == "POLY" {
			badge = paint(color, sgrPoly, badge)
		} else {
			badge = paint(color, sgrKal, badge)
		}
		sb.WriteString(badge + " " + Fit(m.Title, title) + " ")
		n := int(m.YesPrice*float64(bar) + 0.5)
		sb.WriteString(paint(color, sgrCyan, strings.Repeat("█", n)))
		sb.WriteString(paint(color, sgrDim, strings.Repeat("░", bar-n)))
		sb.WriteString(" " + padLeft(fmt.Sprintf("%.1f%%", m.YesPrice*100), 5))
		if spread {
			sb.WriteString(" " + padLeft(fmt.Sprintf("%.1f¢", m.Spread*100), 5))
		}
		if vol {
			sb.WriteString(" " + padLeft(Money(m.Volume24h), 7))
		}
		d := padLeft(fmt.Sprintf("%+.1f%%", m.DeltaPP), 6)
		switch {
		case m.DeltaPP > 0.049:
			d = paint(color, sgrGreen, d)
		case m.DeltaPP < -0.049:
			d = paint(color, sgrRed, d)
		default:
			d = paint(color, sgrDim, d)
		}
		sb.WriteString(" " + d + " ")
		lines = append(lines, sb.String())
	}
	return lines
}
