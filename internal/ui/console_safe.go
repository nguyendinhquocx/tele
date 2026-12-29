package ui

import (
	"runtime"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

var stripForConsole = runtime.GOOS == "windows"

// consoleSafe rewrites the sequences the Windows console measures wider than
// tele does. The renderer moves the cursor by its own count, so one such
// sequence leaves stale cells behind on every later scroll. Each replacement
// keeps the width the layout was computed with. Display only: copied and sent
// text is untouched.
func consoleSafe(s string) string {
	s = norm.NFC.String(s) // decomposed Vietnamese keeps its accents
	// Nearly every frame has nothing to rewrite; this runs on every redraw.
	if strings.IndexFunc(s, needsRewrite) < 0 {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		switch {
		case r >= 0x1F1E6 && r <= 0x1F1FF: // flag: show the two country letters
			b.WriteRune('A' + r - 0x1F1E6)
		case strings.ContainsRune("0123456789#*", r) && keycapAt(runes, i+1) > 0:
			b.WriteRune(r)
			b.WriteRune(' ')
			i += keycapAt(runes, i+1)
		case r == 0x200D: // joined emoji: keep only the first
			i++
			for i+1 < len(runes) && (runes[i+1] == 0xFE0F || isSkinTone(runes[i+1])) {
				i++
			}
		case isSkinTone(r):
		case r >= 0xFE00 && r <= 0xFE0F: // variation selectors agree on width
			b.WriteRune(r)
		case unicode.In(r, unicode.Mn, unicode.Mc, unicode.Me):
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// needsRewrite reports whether r can start a sequence consoleSafe changes.
func needsRewrite(r rune) bool {
	switch {
	case r < 0x300, r >= 0x2500 && r < 0x2600: // ASCII, Latin, box drawing
		return false
	case r == 0x200D, r == 0x20E3, r >= 0x1F1E6 && r <= 0x1F1FF, isSkinTone(r):
		return true
	case r >= 0xFE00 && r <= 0xFE0F:
		return false
	}
	return unicode.In(r, unicode.Mn, unicode.Mc, unicode.Me)
}

func isSkinTone(r rune) bool { return r >= 0x1F3FB && r <= 0x1F3FF }

// keycapAt returns how many runes from i complete a keycap, or 0.
func keycapAt(r []rune, i int) int {
	if i < len(r) && r[i] == 0x20E3 {
		return 1
	}
	if i+1 < len(r) && r[i] == 0xFE0F && r[i+1] == 0x20E3 {
		return 2
	}
	return 0
}
