package app

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
)

func activeStudent(t *testing.T, env *testEnv, email, name string) domain.User {
	t.Helper()
	u, err := domain.NewUser(uuid.New(), email, name, env.clock.now)
	require.NoError(t, err)
	env.users.put(u)
	require.NoError(t, env.roles.Grant(context.Background(), nil, u.ID, domain.RoleStudent))
	return u
}

func TestPutStudentProfileRequiresOnboardingFields(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	u := activeStudent(t, env, "student@example.com", "Student")
	uni := "Cairo University"
	validYear := 2

	// Claiming onboarding is done without a goal is rejected.
	_, err := env.svc.PutStudentProfile(ctx, PutStudentProfileCommand{
		UserID: u.ID,
		Edit: domain.StudentProfileEdit{
			University:     &uni,
			StudyYear:      &validYear,
			OnboardingDone: true,
		},
	})
	ae := requireAppErr(t, err, apperr.KindValidation, "validation_failed")
	require.Contains(t, ae.Fields, "onboardingDone")

	goal := domain.GoalJob
	saved, err := env.svc.PutStudentProfile(ctx, PutStudentProfileCommand{
		UserID: u.ID,
		Edit: domain.StudentProfileEdit{
			University:     &uni,
			StudyYear:      &validYear,
			Goal:           &goal,
			OnboardingDone: true,
		},
		ExpectedVersion: 0,
	})
	require.NoError(t, err)
	require.Equal(t, 1, saved.Version)
	require.True(t, saved.Profile.OnboardingDone)
	require.True(t, env.events.has(EventProfileUpdated))

	// Stale If-Match is a version conflict.
	_, err = env.svc.PutStudentProfile(ctx, PutStudentProfileCommand{
		UserID: u.ID,
		Edit: domain.StudentProfileEdit{
			University:     &uni,
			StudyYear:      &validYear,
			Goal:           &goal,
			OnboardingDone: true,
		},
		ExpectedVersion: 0,
	})
	_ = requireAppErr(t, err, apperr.KindPreconditionFailed, CodeVersionConflict)

	// Onboarding progress survives a fresh refresh of bootstrap.
	env.clock.now = env.clock.now.Add(24 * 60 * 60 * 1e9)
	boot, err := env.svc.Bootstrap(ctx, u.ID)
	require.NoError(t, err)
	require.True(t, boot.OnboardingDone)
}

func TestPutStudentProfileRejectsInvalidValues(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	u := activeStudent(t, env, "validation@example.com", "Student")
	tooYoung := 0
	long := strings.Repeat("ا", domain.MaxBioLength+1)

	tests := []struct {
		name  string
		edit  domain.StudentProfileEdit
		field string
	}{
		{"study year", domain.StudentProfileEdit{StudyYear: &tooYoung}, "studyYear"},
		{"bio", domain.StudentProfileEdit{Bio: &long}, "bio"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := env.svc.PutStudentProfile(ctx, PutStudentProfileCommand{UserID: u.ID, Edit: tc.edit})
			ae := requireAppErr(t, err, apperr.KindValidation, "validation_failed")
			require.Contains(t, ae.Fields, tc.field)
		})
	}
}

func TestPublicUserByHandleHidesSuspendedAndUnapprovedMentorHeadlines(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	u := activeStudent(t, env, "public@example.com", "Public Student")
	handle := "public-student"
	h := domain.Handle(handle)
	u.Handle = &h
	env.users.put(u)

	env.profiles.mentor[u.ID] = domain.MentorProfile{
		UserID:   u.ID,
		Headline: "Private pending headline",
		Status:   domain.MentorPending,
	}
	got, err := env.svc.PublicUserByHandle(ctx, handle)
	require.NoError(t, err)
	require.Equal(t, handle, got.Handle)
	require.Equal(t, "Public Student", got.DisplayName)
	require.Empty(t, got.Headline, "a pending mentor profile must not leak its headline")

	approved := env.profiles.mentor[u.ID]
	approved.Status = domain.MentorApproved
	env.profiles.mentor[u.ID] = approved
	got, err = env.svc.PublicUserByHandle(ctx, handle)
	require.NoError(t, err)
	require.Equal(t, "Private pending headline", got.Headline)

	require.NoError(t, env.users.SetStatus(ctx, nil, u.ID, domain.StatusSuspended))
	_, err = env.svc.PublicUserByHandle(ctx, handle)
	_ = requireAppErr(t, err, apperr.KindNotFound, "not_found")

	_, err = env.svc.PublicUserByHandle(ctx, "missing-handle")
	_ = requireAppErr(t, err, apperr.KindNotFound, "not_found")
}

func TestMentorProfileRequiresMentorRoleAndKeepsAdminStatus(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	u := activeStudent(t, env, "mentor@example.com", "Mentor User")

	_, err := env.svc.GetMentorProfile(ctx, u.ID)
	_ = requireAppErr(t, err, apperr.KindNotFound, "not_found")
	_, err = env.svc.PutMentorProfile(ctx, PutMentorProfileCommand{
		UserID: u.ID,
		Edit: domain.MentorProfileEdit{
			Kind:     domain.MentorCareer,
			Headline: "Backend mentor",
		},
	})
	_ = requireAppErr(t, err, apperr.KindNotFound, "not_found")

	require.NoError(t, env.roles.Grant(ctx, nil, u.ID, domain.RoleMentor))
	level := domain.LevelSenior
	years := 5
	env.profiles.mentor[u.ID] = domain.MentorProfile{
		UserID:             u.ID,
		Kind:               domain.MentorCareer,
		Headline:           "Initial",
		Level:              &level,
		YearsExperience:    &years,
		VerificationLevel:  domain.VerificationProfessional,
		Status:             domain.MentorApproved,
		MaxSessionsPerWeek: domain.DefaultSessionsPerWee,
		Version:            1,
	}

	saved, err := env.svc.PutMentorProfile(ctx, PutMentorProfileCommand{
		UserID: u.ID,
		Edit: domain.MentorProfileEdit{
			Kind:               domain.MentorCareer,
			Headline:           "Updated headline",
			Level:              &level,
			YearsExperience:    &years,
			MaxSessionsPerWeek: 8,
		},
		ExpectedVersion: 1,
	})
	require.NoError(t, err)
	require.Equal(t, 2, saved.Version)
	require.Equal(t, "Updated headline", saved.Profile.Headline)
	require.Equal(t, domain.MentorApproved, saved.Profile.Status,
		"a mentor must not change their own review status")
	require.Equal(t, domain.VerificationProfessional, saved.Profile.VerificationLevel,
		"a mentor must not change their own verification level")
}
