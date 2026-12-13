package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func fullLevels() []Level {
	return []Level{
		{Score: 0, Description: LocalizedText{EN: "Missing"}},
		{Score: 1, Description: LocalizedText{EN: "Aware"}},
		{Score: 2, Description: LocalizedText{EN: "Working"}},
		{Score: 3, Description: LocalizedText{EN: "Expert"}},
	}
}

func validRubric() Rubric {
	return Rubric{
		ID:      uuid.New(),
		Slug:    "backend-mission",
		Version: 1,
		Title:   LocalizedText{AR: "معايير", EN: "Criteria"},
		Status:  RubricDraft,
		Criteria: []Criterion{{
			Key:     "api_design",
			Label:   LocalizedText{EN: "API design"},
			SkillID: uuid.New(),
			Weight:  4,
			Levels:  fullLevels(),
		}},
	}
}

func TestRubricValidate(t *testing.T) {
	if err := validRubric().Validate(); err != nil {
		t.Fatalf("valid rubric rejected: %v", err)
	}

	cases := []struct {
		name   string
		mutate func(*Rubric)
		want   error
	}{
		{"bad slug", func(r *Rubric) { r.Slug = "Backend Mission" }, ErrSlugInvalid},
		{"no criteria", func(r *Rubric) { r.Criteria = nil }, ErrRubricInvalid},
		{"bad key", func(r *Rubric) { r.Criteria[0].Key = "Api" }, ErrRubricInvalid},
		{"duplicate key", func(r *Rubric) { r.Criteria = append(r.Criteria, r.Criteria[0]) }, ErrRubricInvalid},
		{"zero weight", func(r *Rubric) { r.Criteria[0].Weight = 0 }, ErrRubricInvalid},
		{"missing skill", func(r *Rubric) { r.Criteria[0].SkillID = uuid.Nil }, ErrRubricInvalid},
		{"score out of range", func(r *Rubric) { r.Criteria[0].Levels[3].Score = 4 }, ErrRubricInvalid},
		{"duplicate score", func(r *Rubric) { r.Criteria[0].Levels[3].Score = 2 }, ErrRubricInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := validRubric()
			tc.mutate(&r)
			if err := r.Validate(); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestRubricPublishChecks(t *testing.T) {
	r := validRubric()
	if checks := r.PublishChecks(); len(checks) != 0 {
		t.Fatalf("ready rubric blocked: %v", checks.Codes())
	}

	r.Criteria[0].Levels = r.Criteria[0].Levels[:3]
	checks := r.PublishChecks()
	if len(checks) != 1 || checks[0].Code != "criterion_level_missing" {
		t.Fatalf("checks = %v, want one missing level", checks.Codes())
	}

	now := time.Date(2026, time.December, 10, 9, 0, 0, 0, time.UTC)
	if _, err := r.Publish(now); err == nil {
		t.Fatal("publish with a missing level succeeded")
	} else {
		var pe *PublishBlockedError
		if !errors.As(err, &pe) {
			t.Fatalf("err = %v, want PublishBlockedError", err)
		}
	}

	published, err := validRubric().Publish(now)
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	if published.Status != RubricPublished {
		t.Errorf("status = %q, want published", published.Status)
	}
	if _, err := published.Publish(now); !errors.Is(err, ErrRubricImmutable) {
		t.Errorf("republish err = %v, want ErrRubricImmutable", err)
	}
}

func TestLocalizedText(t *testing.T) {
	ar := LocalizedText{AR: "مرحبا"}
	if got := ar.Fallback(LocaleEN); got != "مرحبا" {
		t.Errorf("fallback to ar = %q", got)
	}
	both := LocalizedText{AR: "مرحبا", EN: "Hello"}
	if got := both.Fallback(LocaleEN); got != "Hello" {
		t.Errorf("fallback to en = %q", got)
	}
	if err := (LocalizedText{}).Validate(MaxTitleLength); !errors.Is(err, ErrTextMissing) {
		t.Errorf("empty text err = %v, want ErrTextMissing", err)
	}
}

func TestResourceValidate(t *testing.T) {
	ok := Resource{Title: LocalizedText{EN: "Docs"}, URL: "https://example.com"}
	if err := ok.Validate(); err != nil {
		t.Errorf("https url rejected: %v", err)
	}
	for _, u := range []string{"", "example.com", "ftp://example.com", "javascript:alert(1)"} {
		bad := Resource{Title: LocalizedText{EN: "Docs"}, URL: u}
		if err := bad.Validate(); !errors.Is(err, ErrResourceURLInvalid) {
			t.Errorf("url %q err = %v, want ErrResourceURLInvalid", u, err)
		}
	}
}
