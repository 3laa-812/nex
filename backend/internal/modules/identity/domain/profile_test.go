package domain_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
)

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }

func TestStudentProfileEditValidate(t *testing.T) {
	goal := domain.GoalJob
	tests := []struct {
		name    string
		edit    domain.StudentProfileEdit
		wantErr error
	}{
		{"empty is valid", domain.StudentProfileEdit{}, nil},
		{"full", domain.StudentProfileEdit{
			University:  strPtr("Cairo University"),
			Faculty:     strPtr("Engineering"),
			StudyYear:   intPtr(3),
			Goal:        &goal,
			WeeklyHours: intPtr(10),
			Bio:         strPtr("Backend learner"),
		}, nil},
		{"study year too low", domain.StudentProfileEdit{StudyYear: intPtr(0)}, domain.ErrStudyYearInvalid},
		{"study year too high", domain.StudentProfileEdit{StudyYear: intPtr(8)}, domain.ErrStudyYearInvalid},
		{"weekly hours zero", domain.StudentProfileEdit{WeeklyHours: intPtr(0)}, domain.ErrWeeklyHoursInvalid},
		{"weekly hours too high", domain.StudentProfileEdit{WeeklyHours: intPtr(81)}, domain.ErrWeeklyHoursInvalid},
		{"unknown goal", domain.StudentProfileEdit{Goal: goalOf("travel")}, domain.ErrGoalInvalid},
		{"bio too long", domain.StudentProfileEdit{Bio: strPtr(strings.Repeat("x", domain.MaxBioLength+1))}, domain.ErrBioTooLong},
		{"too many links", domain.StudentProfileEdit{Links: []domain.Link{
			{Label: "a", URL: "https://a.example"}, {Label: "b", URL: "https://b.example"},
			{Label: "c", URL: "https://c.example"}, {Label: "d", URL: "https://d.example"},
			{Label: "e", URL: "https://e.example"}, {Label: "f", URL: "https://f.example"},
		}}, domain.ErrBioTooLong},
		{"link without url", domain.StudentProfileEdit{Links: []domain.Link{{Label: "gh"}}}, domain.ErrBioTooLong},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.edit.Validate(); !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestStudentProfileApplyNormalizes(t *testing.T) {
	p := domain.StudentProfile{UserID: uuid.Must(uuid.NewV7()), Version: 1}
	goal := domain.GoalInternship
	edit := domain.StudentProfileEdit{
		University: strPtr("  Cairo University  "),
		Faculty:    strPtr("   "),
		StudyYear:  intPtr(2),
		Goal:       &goal,
		Bio:        strPtr("  "),
		Links:      []domain.Link{},
	}

	got, err := p.Apply(edit)
	if err != nil {
		t.Fatal(err)
	}
	if got.University == nil || *got.University != "Cairo University" {
		t.Fatalf("university = %v, want trimmed", got.University)
	}
	if got.Faculty != nil {
		t.Fatalf("faculty = %v, want nil for blank input", *got.Faculty)
	}
	if got.Bio != nil {
		t.Fatalf("bio = %v, want nil for blank input", *got.Bio)
	}
	if got.Links != nil {
		t.Fatalf("links = %v, want nil for empty input", got.Links)
	}
	if got.Version != 1 {
		t.Fatalf("version = %d, want unchanged (the database bumps it)", got.Version)
	}
	if p.University != nil {
		t.Fatal("Apply mutated the receiver")
	}
}

func TestStudentProfileOnboardingComplete(t *testing.T) {
	goal := domain.GoalJob
	full := domain.StudentProfileEdit{University: strPtr("CU"), StudyYear: intPtr(3), Goal: &goal}
	if !full.OnboardingComplete() {
		t.Fatal("complete edit reported incomplete")
	}
	missing := domain.StudentProfileEdit{University: strPtr("CU"), StudyYear: intPtr(3)}
	if missing.OnboardingComplete() {
		t.Fatal("incomplete edit reported complete")
	}
}

func TestMentorProfileEditValidate(t *testing.T) {
	level := domain.LevelSenior
	mid := domain.LevelMid
	tests := []struct {
		name    string
		edit    domain.MentorProfileEdit
		wantErr error
	}{
		{"career with level and years", domain.MentorProfileEdit{
			Kind: domain.MentorCareer, Headline: "Backend lead", Level: &level,
			YearsExperience: intPtr(8), MaxSessionsPerWeek: 5,
		}, nil},
		{"career without level", domain.MentorProfileEdit{
			Kind: domain.MentorCareer, Headline: "Backend lead",
			YearsExperience: intPtr(8), MaxSessionsPerWeek: 5,
		}, domain.ErrCareerFieldsMissing},
		{"career without years", domain.MentorProfileEdit{
			Kind: domain.MentorCareer, Headline: "Backend lead",
			Level: &level, MaxSessionsPerWeek: 5,
		}, domain.ErrCareerFieldsMissing},
		{"academic with topics", domain.MentorProfileEdit{
			Kind: domain.MentorAcademicAssistant, Headline: "TA, algorithms",
			Topics: []string{"Algorithms"}, MaxSessionsPerWeek: 5,
		}, nil},
		{"academic without topics", domain.MentorProfileEdit{
			Kind: domain.MentorAcademicDoctor, Headline: "Dr. X", MaxSessionsPerWeek: 5,
		}, domain.ErrAcademicProofMissing},
		{"academic with blank topics", domain.MentorProfileEdit{
			Kind: domain.MentorAcademicTop, Headline: "Top student",
			Topics: []string{"  "}, MaxSessionsPerWeek: 5,
		}, domain.ErrAcademicProofMissing},
		{"unknown kind", domain.MentorProfileEdit{
			Kind: "influencer", Headline: "x", MaxSessionsPerWeek: 5,
		}, domain.ErrMentorKindInvalid},
		{"blank headline", domain.MentorProfileEdit{
			Kind: domain.MentorCareer, Headline: "   ", Level: &mid,
			YearsExperience: intPtr(3), MaxSessionsPerWeek: 5,
		}, domain.ErrHeadlineInvalid},
		{"headline too long", domain.MentorProfileEdit{
			Kind: domain.MentorCareer, Headline: strings.Repeat("x", domain.MaxHeadlineLength+1),
			Level: &mid, YearsExperience: intPtr(3), MaxSessionsPerWeek: 5,
		}, domain.ErrHeadlineInvalid},
		{"sessions out of range", domain.MentorProfileEdit{
			Kind: domain.MentorCareer, Headline: "Lead", Level: &mid,
			YearsExperience: intPtr(3), MaxSessionsPerWeek: 41,
		}, domain.ErrSessionsInvalid},
		{"bad level", domain.MentorProfileEdit{
			Kind: domain.MentorCareer, Headline: "Lead", Level: levelOf("junior"),
			YearsExperience: intPtr(3), MaxSessionsPerWeek: 5,
		}, domain.ErrMentorLevelInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.edit.Validate(); !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestMentorProfileApplyKeepsReviewState(t *testing.T) {
	p := domain.MentorProfile{
		UserID:            uuid.Must(uuid.NewV7()),
		Kind:              domain.MentorCareer,
		Headline:          "Old",
		Status:            domain.MentorApproved,
		VerificationLevel: domain.VerificationUniversity,
		Version:           4,
	}
	level := domain.LevelSenior
	got, err := p.Apply(domain.MentorProfileEdit{
		Kind: domain.MentorCareer, Headline: " New headline ", Level: &level,
		YearsExperience: intPtr(9), Topics: []string{"Go", "Go", " Postgres "},
		Languages: []string{"ar", "ar", "en"}, MaxSessionsPerWeek: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Headline != "New headline" {
		t.Fatalf("headline = %q", got.Headline)
	}
	if len(got.Topics) != 2 || got.Topics[0] != "Go" || got.Topics[1] != "Postgres" {
		t.Fatalf("topics = %v, want trimmed and de-duplicated", got.Topics)
	}
	if len(got.Languages) != 2 {
		t.Fatalf("languages = %v, want de-duplicated", got.Languages)
	}
	if got.Status != domain.MentorApproved || got.VerificationLevel != domain.VerificationUniversity {
		t.Fatalf("review state changed: %q / %q", got.Status, got.VerificationLevel)
	}
	if got.Version != 4 {
		t.Fatalf("version = %d, want unchanged", got.Version)
	}
}

func TestMentorProfilePublicCompany(t *testing.T) {
	company := "Vodafone"
	p := domain.MentorProfile{Company: &company}
	if got := p.PublicCompany(); got == nil || *got != company {
		t.Fatalf("public company = %v", got)
	}
	p.HideCompany = true
	if got := p.PublicCompany(); got != nil {
		t.Fatalf("hidden company leaked: %v", *got)
	}
}

func TestMentorProfileDefaultsSessions(t *testing.T) {
	level := domain.LevelMid
	got := domain.MentorProfileEdit{
		Kind: domain.MentorCareer, Headline: "Lead", Level: &level, YearsExperience: intPtr(4),
	}.Normalize()
	if got.MaxSessionsPerWeek != domain.DefaultSessionsPerWee {
		t.Fatalf("sessions = %d, want default %d", got.MaxSessionsPerWeek, domain.DefaultSessionsPerWee)
	}
}

func TestMentorApplicationDecide(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	reviewer := uuid.Must(uuid.NewV7())
	app := domain.MentorApplication{ID: uuid.Must(uuid.NewV7()), State: domain.ApplicationSubmitted}

	t.Run("approve", func(t *testing.T) {
		got, err := app.Decide(domain.Decision{Approve: true}, reviewer, now)
		if err != nil {
			t.Fatal(err)
		}
		if got.State != domain.ApplicationApproved {
			t.Fatalf("state = %q", got.State)
		}
		if got.ReviewedBy == nil || *got.ReviewedBy != reviewer {
			t.Fatalf("reviewer = %v", got.ReviewedBy)
		}
		if got.ReviewedAt == nil || !got.ReviewedAt.Equal(now) {
			t.Fatalf("reviewed at = %v", got.ReviewedAt)
		}
		if got.Reason != nil {
			t.Fatalf("reason = %v, want nil", *got.Reason)
		}
	})

	t.Run("reject needs a reason", func(t *testing.T) {
		if _, err := app.Decide(domain.Decision{Approve: false}, reviewer, now); !errors.Is(err, domain.ErrRejectionNeedsCause) {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("reject with a reason", func(t *testing.T) {
		got, err := app.Decide(domain.Decision{Approve: false, Reason: "  no proof links  "}, reviewer, now)
		if err != nil {
			t.Fatal(err)
		}
		if got.State != domain.ApplicationRejected {
			t.Fatalf("state = %q", got.State)
		}
		if got.Reason == nil || *got.Reason != "no proof links" {
			t.Fatalf("reason = %v, want trimmed", got.Reason)
		}
	})

	t.Run("cannot decide twice", func(t *testing.T) {
		decided := domain.MentorApplication{State: domain.ApplicationApproved}
		if _, err := decided.Decide(domain.Decision{Approve: true}, reviewer, now); !errors.Is(err, domain.ErrApplicationDecided) {
			t.Fatalf("error = %v", err)
		}
	})
}

func TestCanApply(t *testing.T) {
	if err := domain.CanApply(nil); err != nil {
		t.Fatalf("first application blocked: %v", err)
	}
	pending := &domain.MentorApplication{State: domain.ApplicationSubmitted}
	if err := domain.CanApply(pending); !errors.Is(err, domain.ErrApplicationDecided) {
		t.Fatalf("second pending application allowed: %v", err)
	}
	rejected := &domain.MentorApplication{State: domain.ApplicationRejected}
	if err := domain.CanApply(rejected); err != nil {
		t.Fatalf("re-application after rejection blocked: %v", err)
	}
}

func TestApplicationPayloadValidate(t *testing.T) {
	level := "senior"
	tests := []struct {
		name    string
		payload domain.ApplicationPayload
		wantErr error
	}{
		{"career", domain.ApplicationPayload{
			Kind: domain.MentorCareer, Headline: "Backend lead", Level: &level, YearsExperience: intPtr(7),
		}, nil},
		{"career without level", domain.ApplicationPayload{
			Kind: domain.MentorCareer, Headline: "Backend lead", YearsExperience: intPtr(7),
		}, domain.ErrCareerFieldsMissing},
		{"career with bad level", domain.ApplicationPayload{
			Kind: domain.MentorCareer, Headline: "Backend lead", Level: strPtr("junior"), YearsExperience: intPtr(7),
		}, domain.ErrMentorLevelInvalid},
		{"academic", domain.ApplicationPayload{
			Kind: domain.MentorAcademicDoctor, Headline: "Dr", Topics: []string{"Databases"},
		}, nil},
		{"academic without topics", domain.ApplicationPayload{
			Kind: domain.MentorAcademicDoctor, Headline: "Dr",
		}, domain.ErrAcademicProofMissing},
		{"unknown kind", domain.ApplicationPayload{Kind: "other", Headline: "x"}, domain.ErrMentorKindInvalid},
		{"blank headline", domain.ApplicationPayload{Kind: domain.MentorAcademicDoctor, Headline: " "}, domain.ErrHeadlineInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.payload.Validate(); !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func goalOf(s string) *domain.Goal {
	g := domain.Goal(s)
	return &g
}

func levelOf(s string) *domain.MentorLevel {
	l := domain.MentorLevel(s)
	return &l
}
