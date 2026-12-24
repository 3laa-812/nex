package domain

import "testing"

func TestNormalizeGolden(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"", ""},
		{"  Hello   World  ", "hello world"},
		{"Café", "café"},
		{"أحمد", "احمد"},
		{"إبراهيم", "ابراهيم"},
		{"آمنة", "امنة"},
		{"مُحَمَّد", "محمد"},
		{"السَّلامُ", "السلام"},
		{"تَطْوِيلٌ", "تطويل"},
		{"يا", "يا"},
		{"على", "علي"},
		{"العربيـة", "العربية"},
		{"Hello, World!", "hello, world!"},
		{"  ", ""},
	}
	for _, c := range cases {
		got := Normalize(c.in)
		if got != c.want {
			t.Errorf("Normalize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
