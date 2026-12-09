package ids

import (
	"testing"

	"github.com/google/uuid"
)

func TestV7New(t *testing.T) {
	var g Generator = V7{}
	id := g.New()
	if id == uuid.Nil {
		t.Fatal("New() returned the nil UUID")
	}
	if id.Version() != 7 {
		t.Fatalf("New() version = %d, want 7", id.Version())
	}
}

type fixed struct{ id uuid.UUID }

func (f fixed) New() uuid.UUID { return f.id }

func TestGeneratorCanBeFaked(t *testing.T) {
	want := uuid.MustParse("019b0000-0000-7000-8000-000000000001")
	var g Generator = fixed{id: want}
	if got := g.New(); got != want {
		t.Fatalf("New() = %s, want %s", got, want)
	}
}
