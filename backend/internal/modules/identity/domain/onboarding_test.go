package domain

import (
	"errors"
	"testing"
)

func TestStudentProfileOnboardingRequiresMinimumFields(t *testing.T) {
	uni := "Cairo University"
	year := 2
	goal := GoalJob
	full := StudentProfileEdit{University: &uni, StudyYear: &year, Goal: &goal, OnboardingDone: true}

	if _, err := (StudentProfile{}).Apply(full); err != nil {
		t.Fatalf("complete onboarding rejected: %v", err)
	}

	missing := []StudentProfileEdit{
		{University: &uni, StudyYear: &year, OnboardingDone: true},
		{University: &uni, Goal: &goal, OnboardingDone: true},
		{StudyYear: &year, Goal: &goal, OnboardingDone: true},
	}
	for i, edit := range missing {
		if _, err := (StudentProfile{}).Apply(edit); !errors.Is(err, ErrOnboardingIncomplete) {
			t.Fatalf("case %d: error = %v, want ErrOnboardingIncomplete", i, err)
		}
	}

	// Partial progress is allowed as long as the user does not claim done.
	if _, err := (StudentProfile{}).Apply(StudentProfileEdit{University: &uni}); err != nil {
		t.Fatalf("partial onboarding rejected: %v", err)
	}
}
