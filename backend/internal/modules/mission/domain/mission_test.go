package domain

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

func validMission() Mission {
	return Mission{
		ID:         uuid.New(),
		Slug:       "incident-response",
		Title:      LocalizedText{"ar": "استجابة", "en": "Incident response"},
		Brief:      LocalizedText{"ar": "نبذة", "en": "Brief"},
		Kind:       KindIndividual,
		TeamMin:    1,
		TeamMax:    1,
		Difficulty: 2,
		EstHours:   4,
		RubricID:   uuid.New(),
		Deliverables: []Deliverable{
			{Key: "repo", Type: DeliverableRepo, Required: true},
		},
	}
}

func TestValidateAcceptsValidMission(t *testing.T) {
	if err := validMission().Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
}

func TestValidateRejectsBadKind(t *testing.T) {
	m := validMission()
	m.Kind = "solo"
	if err := m.Validate(); !errors.Is(err, ErrKindInvalid) {
		t.Fatalf("err = %v, want ErrKindInvalid", err)
	}
}

func TestValidateRejectsBadTeamSize(t *testing.T) {
	m := validMission()
	m.TeamMax = 0
	if err := m.Validate(); err == nil {
		t.Fatal("expected invalid team size")
	}
}

func TestValidateRejectsBadDifficulty(t *testing.T) {
	m := validMission()
	m.Difficulty = 4
	if err := m.Validate(); err == nil {
		t.Fatal("expected invalid difficulty")
	}
}

func TestValidateRejectsBadDeliverable(t *testing.T) {
	m := validMission()
	m.Deliverables[0].Type = "video"
	if err := m.Validate(); err == nil {
		t.Fatal("expected invalid deliverable type")
	}
}
