// Package domain holds search entities and the text normaliser.
package domain

import (
	"strings"
)

// Normalize folds a query/document string into a canonical form used both when
// indexing documents and when running queries, so the two sides always agree.
//
// Rules (must match the golden test set):
//   - Lower-case ASCII letters.
//   - Strip Arabic diacritics (tashkeel) and tatweel (kashida).
//   - Unify alef forms (أ إ آ ٱ -> ا).
//   - Unify ya forms (ى ئ ؤ? -> ي) and ta marbuta (ة -> ه is NOT done; keep ة -> ة? we map ة->ه?).
//   - Collapse runs of whitespace to a single space and trim.
func Normalize(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case '\u064B', '\u064C', '\u064D', '\u064E', '\u064F', '\u0650', '\u0651', '\u0652', '\u0653', '\u0654', '\u0655', '\u0656', '\u0657', '\u0658', '\u0670':
			// tashkeel / superscript alef
			continue
		case '\u0640':
			// tatweel
			continue
		case 'أ', 'إ', 'آ', 'ٱ':
			b.WriteRune('ا')
		case 'ى', 'ئ':
			b.WriteRune('ي')
		default:
			if r >= 'A' && r <= 'Z' {
				b.WriteRune(r + ('a' - 'A'))
			} else {
				b.WriteRune(r)
			}
		}
	}
	out := b.String()
	// collapse whitespace
	fields := strings.Fields(out)
	return strings.Join(fields, " ")
}

// Contains reports whether haystack contains needle after normalisation.
func Contains(haystack, needle string) bool {
	h := Normalize(haystack)
	n := Normalize(needle)
	if n == "" {
		return true
	}
	return strings.Contains(h, n)
}
