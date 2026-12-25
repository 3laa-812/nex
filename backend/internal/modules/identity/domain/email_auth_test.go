package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name string
		pw   string
		want error
	}{
		{"empty", "", ErrPasswordInvalid},
		{"too short", "1234567", ErrPasswordInvalid},
		{"minimum", "12345678", nil},
		{"maximum", strings.Repeat("a", 72), nil},
		{"too long", strings.Repeat("a", 73), ErrPasswordInvalid},
		{"whitespace only", "        ", ErrPasswordInvalid},
		{"keeps spaces", " pass word ", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidatePassword(tc.pw); !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
}
