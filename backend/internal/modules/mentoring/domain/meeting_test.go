package domain

import "testing"

func TestValidateMeetingURL(t *testing.T) {
	valid := []string{
		"https://meet.jit.si/nex-123",
		"https://meet.my-school.edu/session/abc",
		"https://8.8.8.8/room",
	}
	for _, u := range valid {
		if err := ValidateMeetingURL(u); err != nil {
			t.Errorf("ValidateMeetingURL(%q) = %v, want nil", u, err)
		}
	}
	invalid := []string{
		"",
		"http://meet.jit.si/room",
		"https://meet.example.com/room",
		"https://localhost/room",
		"https://127.0.0.1/room",
		"https://10.0.0.5/room",
		"https://192.168.1.10/room",
		"https://169.254.169.254/latest",
		"https://[::1]/room",
		"https://internal.local/room",
		"https://intranet/room",
		"https://127.1/room",
		"https://2130706433/room",
		"https://0x7f.0.0.1/room",
		"https://user:pass@meet.jit.si/room",
	}
	for _, u := range invalid {
		if err := ValidateMeetingURL(u); err == nil {
			t.Errorf("ValidateMeetingURL(%q) = nil, want error", u)
		}
	}
}
