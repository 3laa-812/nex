package domain

import "strings"

// Locale is a supported content language.
type Locale string

// The two supported languages. Arabic is the default, so it is the fallback.
const (
	LocaleAR Locale = "ar"
	LocaleEN Locale = "en"
)

// Content length limits. They are the authoring limits of one language.
const (
	MaxTitleLength       = 200
	MaxDescriptionLength = 2000
	MaxOutcomeLength     = 500
)

// LocalizedText is authored content in both supported languages. It matches the
// jsonb columns of the catalog tables: {"ar": "...", "en": "..."}.
type LocalizedText struct {
	AR string `json:"ar"`
	EN string `json:"en"`
}

// Empty reports whether neither language carries text.
func (t LocalizedText) Empty() bool {
	return strings.TrimSpace(t.AR) == "" && strings.TrimSpace(t.EN) == ""
}

// Fallback returns the text in the requested locale, or the other language when
// that one is empty (domain rules §1).
func (t LocalizedText) Fallback(locale Locale) string {
	ar, en := strings.TrimSpace(t.AR), strings.TrimSpace(t.EN)
	if locale == LocaleEN {
		if en != "" {
			return en
		}
		return ar
	}
	if ar != "" {
		return ar
	}
	return en
}

// Validate checks that at least one language is present and that neither
// exceeds limit characters.
func (t LocalizedText) Validate(limit int) error {
	if t.Empty() {
		return ErrTextMissing
	}
	if len([]rune(t.AR)) > limit || len([]rune(t.EN)) > limit {
		return ErrTextTooLong
	}
	return nil
}

// SlugRules describes the slug rule in prose for problem details.
const SlugRules = "lowercase letters and digits, words joined by single hyphens, at most 80 characters"

// ValidSlug reports whether s is a lowercase hyphenated slug of 1 to 80
// characters, with no leading, trailing or double hyphen.
func ValidSlug(s string) bool {
	if s == "" || len(s) > 80 {
		return false
	}
	prevHyphen := true // a leading hyphen is rejected by this start value
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			prevHyphen = false
		case r == '-':
			if prevHyphen {
				return false
			}
			prevHyphen = true
		default:
			return false
		}
	}
	return !prevHyphen
}
