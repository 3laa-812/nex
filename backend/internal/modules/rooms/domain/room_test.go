package domain

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestCreateInputNormalizeAndValidate(t *testing.T) {
	in := CreateInput{Kind: KindStudy, Title: "Go group", Capacity: 5}.Normalize()
	if in.Visibility != VisibilityPublic || string(in.Subject) != "{}" {
		t.Fatalf("normalize: visibility=%q subject=%s", in.Visibility, in.Subject)
	}
	if err := in.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}

	bad := []CreateInput{
		{Kind: "x", Title: "ok", Capacity: 5, Visibility: VisibilityPublic, Subject: json.RawMessage(`{}`)},
		{Kind: KindStudy, Title: " ", Capacity: 5, Visibility: VisibilityPublic, Subject: json.RawMessage(`{}`)},
		{Kind: KindStudy, Title: "ok", Capacity: 1, Visibility: VisibilityPublic, Subject: json.RawMessage(`{}`)},
		{Kind: KindStudy, Title: "ok", Capacity: 51, Visibility: VisibilityPublic, Subject: json.RawMessage(`{}`)},
		{Kind: KindStudy, Title: "ok", Capacity: 5, Visibility: "invite+", Subject: json.RawMessage(`{}`)},
		{Kind: KindStudy, Title: "ok", Capacity: 5, Visibility: VisibilityPublic, Subject: json.RawMessage(`not-json`)},
	}
	for i, in := range bad {
		if err := in.Validate(); !errors.Is(err, ErrInvalidRoom) {
			t.Fatalf("case %d: err = %v, want ErrInvalidRoom", i, err)
		}
	}
}

func TestKindAndVisibility(t *testing.T) {
	for _, k := range []RoomKind{KindFocus, KindStudy, KindMission, KindMockInterview} {
		if !k.Valid() {
			t.Fatalf("kind %q should be valid", k)
		}
	}
	if RoomKind("other").Valid() {
		t.Fatal("unknown kind must be invalid")
	}
	if !VisibilityPublic.Valid() || !VisibilityInvite.Valid() || Visibility("x").Valid() {
		t.Fatal("visibility check failed")
	}
}
