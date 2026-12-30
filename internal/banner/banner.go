// Package banner renders the LONGSHOT ASCII art title banner, in a full and
// a compact variant, optionally with a 24-bit cyan -> indigo -> magenta
// gradient.
package banner

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Subtitle is the line printed under the art.
const Subtitle = "Polymarket × Kalshi Terminal Watcher"

// FullMinWidth is the minimum terminal width at which the full banner is used
// automatically. Below it the compact banner is chosen.
const FullMinWidth = 76

const word = "LONGSHOT"

// fullGlyphs is a block-style ("shadow") font, six rows tall.
var fullGlyphs = map[rune][]string{
	'L': {
		"██╗     ",
		"██║     ",
		"██║     ",
		"██║     ",
		"███████╗",
		"╚══════╝",
	},
	'O': {
		" ██████╗ ",
		"██╔═══██╗",
		"██║   ██║",
		"██║   ██║",
		"╚██████╔╝",
		" ╚═════╝ ",
	},
	'N': {
		"███╗   ██╗",
		"████╗  ██║",
		"██╔██╗ ██║",
		"██║╚██╗██║",
		"██║ ╚████║",
		"╚═╝  ╚═══╝",
	},
	'G': {
		" ██████╗ ",
		"██╔════╝ ",
		"██║  ███╗",
		"██║   ██║",
		"╚██████╔╝",
		" ╚═════╝ ",
	},
	'S': {
		"███████╗",
		"██╔════╝",
		"███████╗",
		"╚════██║",
		"███████║",
		"╚══════╝",
	},
	'H': {
		"██╗  ██╗",
		"██║  ██║",
		"███████║",
		"██╔══██║",
		"██║  ██║",
		"╚═╝  ╚═╝",
	},
	'T': {
		"████████╗",
		"╚══██╔══╝",
		"   ██║   ",
		"   ██║   ",
		"   ██║   ",
		"   ╚═╝   ",
	},
	' ': {
		"  ",
		"  ",
		"  ",
		"  ",
		"  ",
		"  ",
	},
}

// compactGlyphs is a two-row half-block font used for narrow screens.
var compactGlyphs = map[rune][]string{
	'L': {"█  ", "█▄▄"},
	'O': {"█▀█", "█▄█"},
	'N': {"█▄▀", "█ █"},
	'G': {"█▀▀", "█▄▀"},
	'S': {"█▀▀", "▄▄█"},
	'H': {"█ █", "█▀█"},
	'T': {"▀█▀", " █ "},
	' ': {" ", " "},
}

var (
	fullArt    = compose(fullGlyphs, word, "", 6)
	compactArt = compose(compactGlyphs, word, " ", 2)
)

func compose(glyphs map[rune][]string, w, sep string, rows int) []string {
	out := make([]string, rows)
	for i, ch := range w {
		g := glyphs[ch]
		width := 0
		for _, r := range g {
			if n := utf8.RuneCountInString(r); n > width {
				width = n
			}
		}
		for r := 0; r < rows; r++ {
			cell := g[r]
			cell += strings.Repeat(" ", width-utf8.RuneCountInString(cell))
			if i > 0 {
				out[r] += sep
			}
			out[r] += cell
		}
	}
	for r := range out {
		out[r] = strings.TrimRight(out[r], " ")
	}
	return out
}

// Options controls rendering.
type Options struct {
	Compact bool // use the compact two-row banner
	Color   bool // emit 24-bit ANSI gradient colors
}

// FullWidth returns the display width of the full banner art.
func FullWidth() int { return maxWidth(fullArt) }

// CompactWidth returns the display width of the compact banner art.
func CompactWidth() int { return maxWidth(compactArt) }

func maxWidth(lines []string) int {
	w := 0
	for _, l := range lines {
		if n := utf8.RuneCountInString(l); n > w {
			w = n
		}
	}
	return w
}

// UseCompact reports whether the compact banner should be used. forced is the
// --compact flag; width is the terminal width (0 = unknown, treated as wide).
func UseCompact(forced bool, width int) bool {
	if forced {
		return true
	}
	return width > 0 && width < FullMinWidth
}

// ColorEnabled decides whether ANSI color should be used.
//
//	noColorFlag  --no-color: always wins
//	forceColor   --color: forces color on (beats NO_COLOR and non-TTY output)
//	isTTY        whether the output is a terminal
//
// NO_COLOR (set and non-empty) and TERM=dumb disable color.
func ColorEnabled(noColorFlag, forceColor, isTTY bool, getenv func(string) string) bool {
	if noColorFlag {
		return false
	}
	if forceColor {
		return true
	}
	if getenv != nil {
		if getenv("NO_COLOR") != "" {
			return false
		}
		if getenv("TERM") == "dumb" {
			return false
		}
	}
	return isTTY
}

// Lines returns the banner as individual lines (no trailing newlines).
func Lines(o Options) []string {
	art := fullArt
	if o.Compact {
		art = compactArt
	}
	w := maxWidth(art)
	lines := make([]string, 0, len(art)+1)
	for _, l := range art {
		if o.Color {
			l = Colorize(l, w)
		}
		lines = append(lines, l)
	}
	sub := Subtitle
	if o.Color {
		sub = Colorize(sub, utf8.RuneCountInString(sub))
	}
	lines = append(lines, sub)
	return lines
}

// Render returns the banner as a single string ending in a newline.
func Render(o Options) string {
	return strings.Join(Lines(o), "\n") + "\n"
}

// Gradient returns the RGB color for position t in [0,1] along the
// cyan -> indigo -> magenta gradient.
func Gradient(t float64) (r, g, b int) {
	stops := [3][3]float64{
		{0, 229, 255},  // cyan
		{99, 102, 241}, // indigo
		{232, 62, 214}, // magenta
	}
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	seg := 0
	local := t * 2
	if local >= 1 {
		seg = 1
		local -= 1
	}
	a, c := stops[seg], stops[seg+1]
	f := func(i int) int { return int(a[i] + (c[i]-a[i])*local + 0.5) }
	return f(0), f(1), f(2)
}

// Colorize applies the gradient across width columns to the visible
// (non-space) runes of line.
func Colorize(line string, width int) string {
	if width < 2 {
		width = 2
	}
	var sb strings.Builder
	col := 0
	for _, r := range line {
		if r == ' ' {
			sb.WriteRune(r)
		} else {
			cr, cg, cb := Gradient(float64(col) / float64(width-1))
			fmt.Fprintf(&sb, "\x1b[38;2;%d;%d;%dm%c", cr, cg, cb, r)
		}
		col++
	}
	sb.WriteString("\x1b[0m")
	return sb.String()
}

var ansiRe = regexp.MustCompile("\x1b\\[[0-9;?]*[A-Za-z]")

// StripANSI removes ANSI CSI escape sequences from s.
func StripANSI(s string) string { return ansiRe.ReplaceAllString(s, "") }
