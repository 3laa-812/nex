package domain

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }

func TestStudentProfileEditValidate(t *testing.T) {
	goal := GoalJob
	tests := []struct {
		name    string
		edit    StudentProfileEdit
		wantErr error
	}{
		{"empty is valid", StudentProfileEdit{}, nil},
		{"full", StudentProfileEdit{
			University:  strPtr("Cairo University"),
			Faculty:     strPtr("Engineering"),
			StudyYear:   intPtr(3),
			Goal:        &goal,
			WeeklyHours: intPtr(10),
			Bio:         strPtr("Backend learner"),
		}, nil},
		{"study year too low", StudentProfileEdit{StudyYear: intPtr(0)}, ErrStudyYearInvalid},
		{"study year too high", StudentProfileEdit{StudyYear: intPtr(8)}, ErrStudyYearInvalid},
		{"weekly hours zero", StudentProfileEdit{WeeklyHours: intPtr(0)}, ErrWeeklyHoursInvalid},
		{"weekly hours too high", StudentProfileEdit{WeeklyHours: intPtr(81)}, ErrWeeklyHoursInvalid},
		{"unknown goal", StudentProfileEdit{Goal: goalOf("travel")}, ErrGoalInvalid},
		{"bio too long", StudentProfileEdit{Bio: strPtr(strings.Repeat("x", MaxBioLength+1))}, ErrBioTooLong},
		{"too many links", StudentProfileEdit{Links: []Link{
			{Label: "a", URL: "https://a.example"},
			{Label: "b", URL: "https://b.example"},
			{Label: "c", URL: "https://c.example"},
			{Label: "d", URL: "https://d.example"},
			{Label: "e", URL: "https://e.example"},
			{Label: "f", URL: "https://f.example"},
		}}, ErrBioTooLong},
		{"link without url", StudentProfileEdit{Links: []Link{{Label: "gh"}}}, ErrBioTooLong},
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
	p := StudentProfile{UserID: uuid.Must(uuid.NewV7()), Version: 1}
	goal := GoalInternship
	edit := StudentProfileEdit{
		University: strPtr("  Cairo University  "),
		Faculty:    strPtr("   "),
		StudyYear:  intPtr(2),
		Goal:       &goal,
		Bio:        strPtr("  "),
		Links:      []Link{},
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
	goal := GoalJob
	full := StudentProfileEdit{University: strPtr("CU"), StudyYear: intPtr(3), Goal: &goal}
	if !full.OnboardingComplete() {
		t.Fatal("complete edit reported incomplete")
	}
	missing := StudentProfileEdit{University: strPtr("CU"), StudyYear: intPtr(3)}
	if missing.OnboardingComplete() {
		t.Fatal("incomplete edit reported complete")
	}
}

func TestMentorProfileEditValidate(t *testing.T) {
	level := LevelSenior
	mid := LevelMid
	tests := []struct {
		name    string
		edit    MentorProfileEdit
		wantErr error
	}{
		{"career with level and years", MentorProfileEdit{
			Kind: MentorCareer, Headline: "Backend lead", Level: &level,
			YearsExperience: intPtr(8), MaxSessionsPerWeek: 5,
		}, nil},
		{"career without level", MentorProfileEdit{
			Kind: MentorCareer, Headline: "Backend lead",
			YearsExperience: intPtr(8), MaxSessionsPerWeek: 5,
		}, ErrCareerFieldsMissing},
		{"career without years", MentorProfileEdit{
			Kind: MentorCareer, Headline: "Backend lead",
			Level: &level, MaxSessionsPerWeek: 5,
		}, ErrCareerFieldsMissing},
		{"academic with topics", MentorProfileEdit{
			Kind: MentorAcademicAssistant, Headline: "TA, algorithms",
			Topics: []string{"Algorithms"}, MaxSessionsPerWeek: 5,
		}, nil},
		{"academic without topics", MentorProfileEdit{
			Kind: MentorAcademicDoctor, Headline: "Dr. X", MaxSessionsPerWeek: 5,
		}, ErrAcademicProofMissing},
		{"academic with blank topics", MentorProfileEdit{
			Kind: MentorAcademicTop, Headline: "Top student",
			Topics: []string{"  "}, MaxSessionsPerWeek: 5,
		}, ErrAcademicProofMissing},
		{"unknown kind", MentorProfileEdit{
			Kind: "influencer", Headline: "x", MaxSessionsPerWeek: 5,
		}, ErrMentorKindInvalid},
		{"blank headline", MentorProfileEdit{
			Kind: MentorCareer, Headline: "   ", Level: &mid,
			YearsExperience: intPtr(3), MaxSessionsPerWeek: 5,
		}, ErrHeadlineInvalid},
		{"headline too long", MentorProfileEdit{
			Kind: MentorCareer, Headline: strings.Repeat("x", MaxHeadlineLength+1),
			Level: &mid, YearsExperience: intPtr(3), MaxSessionsPerWeek: 5,
		}, ErrHeadlineInvalid},
		{"sessions out of range", MentorProfileEdit{
			Kind: MentorCareer, Headline: "Lead", Level: &mid,
			YearsExperience: intPtr(3), MaxSessionsPerWeek: 41,
		}, ErrSessionsInvalid},
		{"bad level", MentorProfileEdit{
			Kind: MentorCareer, Headline: "Lead", Level: levelOf("junior"),
			YearsExperience: intPtr(3), MaxSessionsPerWeek: 5,
		}, ErrMentorLevelInvalid},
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
	p := MentorProfile{
		UserID:            uuid.Must(uuid.NewV7()),
		Kind:              MentorCareer,
		Headline:          "Old",
		Status:            MentorApproved,
		VerificationLevel: VerificationUniversity,
		Version:           4,
	}
	level := LevelSenior
	got, err := p.Apply(MentorProfileEdit{
		Kind: MentorCareer, Headline: " New headline ", Level: &level,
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
	if got.Status != MentorApproved || got.VerificationLevel != VerificationUniversity {
		t.Fatalf("review state changed: %q / %q", got.Status, got.VerificationLevel)
	}
	if got.Version != 4 {
		t.Fatalf("version = %d, want unchanged", got.Version)
	}
}

func TestMentorProfilePublicCompany(t *testing.T) {
	company := "Vodafone"
	p := MentorProfile{Company: &company}
	if got := p.PublicCompany(); got == nil || *got != company {
		t.Fatalf("public company = %v", got)
	}
	p.HideCompany = true
	if got := p.PublicCompany(); got != nil {
		t.Fatalf("hidden company leaked: %v", *got)
	}
}

func TestMentorProfileDefaultsSessions(t *testing.T) {
	level := LevelMid
	got := MentorProfileEdit{
		Kind: MentorCareer, Headline: "Lead", Level: &level, YearsExperience: intPtr(4),
	}.Normalize()
	if got.MaxSessionsPerWeek != DefaultSessionsPerWee {
		t.Fatalf("sessions = %d, want default %d", got.MaxSessionsPerWeek, DefaultSessionsPerWee)
	}
}

func TestMentorApplicationDecide(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	reviewer := uuid.Must(uuid.NewV7())
	app := MentorApplication{ID: uuid.Must(uuid.NewV7()), State: ApplicationSubmitted}

	t.Run("approve", func(t *testing.T) {
		got, err := app.Decide(Decision{Approve: true}, reviewer, now)
		if err != nil {
			t.Fatal(err)
		}
		if got.State != ApplicationApproved {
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
		if _, err := app.Decide(Decision{Approve: false}, reviewer, now); !errors.Is(err, ErrRejectionNeedsCause) {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("reject with a reason", func(t *testing.T) {
		got, err := app.Decide(Decision{Approve: false, Reason: "  no proof links  "}, reviewer, now)
		if err != nil {
			t.Fatal(err)
		}
		if got.State != ApplicationRejected {
			t.Fatalf("state = %q", got.State)
		}
		if got.Reason == nil || *got.Reason != "no proof links" {
			t.Fatalf("reason = %v, want trimmed", got.Reason)
		}
	})

	t.Run("cannot decide twice", func(t *testing.T) {
		decided := MentorApplication{State: ApplicationApproved}
		if _, err := decided.Decide(Decision{Approve: true}, reviewer, now); !errors.Is(err, ErrApplicationDecided) {
			t.Fatalf("error = %v", err)
		}
	})
}

func TestCanApply(t *testing.T) {
	if err := CanApply(nil); err != nil {
		t.Fatalf("first application blocked: %v", err)
	}
	pending := &MentorApplication{State: ApplicationSubmitted}
	if err := CanApply(pending); !errors.Is(err, ErrApplicationDecided) {
		t.Fatalf("second pending application allowed: %v", err)
	}
	rejected := &MentorApplication{State: ApplicationRejected}
	if err := CanApply(rejected); err != nil {
		t.Fatalf("re-application after rejection blocked: %v", err)
	}
}

func TestApplicationPayloadValidate(t *testing.T) {
	level := "senior"
	tests := []struct {
		name    string
		payload ApplicationPayload
		wantErr error
	}{
		{"career", ApplicationPayload{
			Kind: MentorCareer, Headline: "Backend lead", Level: &level, YearsExperience: intPtr(7),
		}, nil},
		{"career without level", ApplicationPayload{
			Kind: MentorCareer, Headline: "Backend lead", YearsExperience: intPtr(7),
		}, ErrCareerFieldsMissing},
		{"career with bad level", ApplicationPayload{
			Kind: MentorCareer, Headline: "Backend lead", Level: strPtr("junior"), YearsExperience: intPtr(7),
		}, ErrMentorLevelInvalid},
		{"academic", ApplicationPayload{
			Kind: MentorAcademicDoctor, Headline: "Dr", Topics: []string{"Databases"},
		}, nil},
		{"academic without topics", ApplicationPayload{
			Kind: MentorAcademicDoctor, Headline: "Dr",
		}, ErrAcademicProofMissing},
		{"unknown kind", ApplicationPayload{Kind: "other", Headline: "x"}, ErrMentorKindInvalid},
		{"blank headline", ApplicationPayload{Kind: MentorAcademicDoctor, Headline: " "}, ErrHeadlineInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.payload.Validate(); !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func goalOf(s string) *Goal {
	g := Goal(s)
	return &g
}

func levelOf(s string) *MentorLevel {
	l := MentorLevel(s)
	return &l
}
