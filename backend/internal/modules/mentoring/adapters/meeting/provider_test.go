package meeting

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestProviderCreateMeeting(t *testing.T) {
	p, err := New("https://meet.jit.si/")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	id := uuid.MustParse("018f0000-0000-7000-8000-000000000001")
	got, err := p.CreateMeeting(context.Background(), id)
	if err != nil {
		t.Fatalf("CreateMeeting: %v", err)
	}
	want := "https://meet.jit.si/nex-" + id.String()
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if _, err := New("http://meet.jit.si"); err == nil {
		t.Fatal("http base URL must be rejected")
	}
	if _, err := New("https://meet.example.com"); err == nil {
		t.Fatal("example.com base URL must be rejected")
	}
}
