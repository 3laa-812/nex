package http

import "testing"

func TestETagFor(t *testing.T) {
	if got := etagFor(3); got != `"3"` {
		t.Errorf("etagFor(3) = %s, want \"3\"", got)
	}
}

func TestETagMatches(t *testing.T) {
	cases := []struct {
		header string
		etag   string
		want   bool
	}{
		{`"3"`, `"3"`, true},
		{`W/"3"`, `"3"`, true},
		{`"2", "3"`, `"3"`, true},
		{`*`, `"3"`, true},
		{`"2"`, `"3"`, false},
		{"", `"3"`, false},
		{`"3"`, `"4"`, false},
	}
	for _, tc := range cases {
		if got := etagMatches(tc.header, tc.etag); got != tc.want {
			t.Errorf("etagMatches(%q, %s) = %v, want %v", tc.header, tc.etag, got, tc.want)
		}
	}
}
