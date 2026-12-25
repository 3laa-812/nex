package app

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
)

func careerPayload() domain.ApplicationPayload {
	level := "senior"
	years := 6
	return domain.ApplicationPayload{
		Kind:            domain.MentorCareer,
		Headline:        "Senior backend engineer",
		Level:           &level,
		YearsExperience: &years,
		Topics:          []string{"Go", "PostgreSQL"},
	}
}

func TestSubmitApplicationValidatesPayloadAndQueue(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	u := activeStudent(t, env, "applicant@example.com", "Applicant")

	missing := careerPayload()
	missing.Level = nil
	_, err := env.svc.SubmitApplication(ctx, SubmitApplicationCommand{UserID: u.ID, Payload: missing})
	ae := requireAppErr(t, err, apperr.KindValidation, "validation_failed")
	require.Contains(t, ae.Fields, "level")

	first, err := env.svc.SubmitApplication(ctx, SubmitApplicationCommand{UserID: u.ID, Payload: careerPayload()})
	require.NoError(t, err)
	require.Equal(t, domain.ApplicationSubmitted, first.Application.State)
	require.True(t, env.events.has(EventMentorApplicationSubmitted))

	_, err = env.svc.SubmitApplication(ctx, SubmitApplicationCommand{UserID: u.ID, Payload: careerPayload()})
	_ = requireAppErr(t, err, apperr.KindConflict, CodeInvalidState)

	_, err = env.svc.DecideApplication(ctx, DecideApplicationCommand{
		ApplicationID: first.Application.ID,
		ReviewerID:    uuid.New(),
		Approve:       false,
	})
	ae = requireAppErr(t, err, apperr.KindValidation, "validation_failed")
	require.Contains(t, ae.Fields, "reason")

	rejected, err := env.svc.DecideApplication(ctx, DecideApplicationCommand{
		ApplicationID: first.Application.ID,
		ReviewerID:    uuid.New(),
		Approve:       false,
		Reason:        "Add proof links",
	})
	require.NoError(t, err)
	require.Equal(t, domain.ApplicationRejected, rejected.Application.State)
	require.Len(t, env.audit.entries, 1)
	require.Equal(t, "identity.mentor_application.reject", env.audit.entries[0].Action)
	require.False(t, hasRoleForTest(env, u.ID, domain.RoleMentor))

	// A rejected applicant may submit a new application.
	second, err := env.svc.SubmitApplication(ctx, SubmitApplicationCommand{UserID: u.ID, Payload: careerPayload()})
	require.NoError(t, err)
	require.NotEqual(t, first.Application.ID, second.Application.ID)

	_, err = env.svc.DecideApplication(ctx, DecideApplicationCommand{
		ApplicationID: first.Application.ID,
		ReviewerID:    uuid.New(),
		Approve:       true,
	})
	_ = requireAppErr(t, err, apperr.KindConflict, CodeInvalidState)
}

func TestApproveApplicationGrantsMentorProfileAndPermissions(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	u := activeStudent(t, env, "approved@example.com", "Approved Mentor")
	app, err := env.svc.SubmitApplication(ctx, SubmitApplicationCommand{UserID: u.ID, Payload: careerPayload()})
	require.NoError(t, err)
	reviewer := uuid.New()

	decided, err := env.svc.DecideApplication(ctx, DecideApplicationCommand{
		ApplicationID: app.Application.ID,
		ReviewerID:    reviewer,
		Approve:       true,
	})
	require.NoError(t, err)
	require.Equal(t, domain.ApplicationApproved, decided.Application.State)
	require.NotNil(t, decided.Application.ReviewedBy)
	require.Equal(t, reviewer, *decided.Application.ReviewedBy)

	require.True(t, hasRoleForTest(env, u.ID, domain.RoleMentor))
	profile, err := env.profiles.GetMentor(ctx, nil, u.ID)
	require.NoError(t, err)
	require.Equal(t, domain.MentorApproved, profile.Status)
	require.Equal(t, "Senior backend engineer", profile.Headline)
	require.Equal(t, domain.MentorCareer, profile.Kind)
	require.NotNil(t, profile.Level)
	require.Equal(t, domain.LevelSenior, *profile.Level)
	require.NotNil(t, profile.YearsExperience)
	require.Equal(t, 6, *profile.YearsExperience)
	require.True(t, env.events.has(EventMentorApproved))

	require.Len(t, env.audit.entries, 1)
	require.Equal(t, "identity.mentor_application.approve", env.audit.entries[0].Action)
	require.Equal(t, app.Application.ID, env.audit.entries[0].TargetID)

	// The approved mentor can now read and edit their profile through the API.
	view, err := env.svc.GetMentorProfile(ctx, u.ID)
	require.NoError(t, err)
	require.Equal(t, profile.Version, view.Version)
	require.Equal(t, domain.MentorApproved, view.Profile.Status)

	// A second decision is refused.
	_, err = env.svc.DecideApplication(ctx, DecideApplicationCommand{
		ApplicationID: app.Application.ID,
		ReviewerID:    uuid.New(),
		Approve:       true,
	})
	_ = requireAppErr(t, err, apperr.KindConflict, CodeInvalidState)
}

func TestSubmitApplicationBlocksInactiveUser(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	u, err := domain.NewUser(uuid.New(), "suspended@example.com", "Suspended", env.clock.now)
	require.NoError(t, err)
	u.Status = domain.StatusSuspended
	env.users.put(u)

	_, err = env.svc.SubmitApplication(ctx, SubmitApplicationCommand{UserID: u.ID, Payload: careerPayload()})
	_ = requireAppErr(t, err, apperr.KindForbidden, CodeAccountBlocked)
}

func hasRoleForTest(env *testEnv, userID uuid.UUID, role domain.Role) bool {
	roles, _ := env.roles.List(context.Background(), nil, userID)
	for _, r := range roles {
		if r == role {
			return true
		}
	}
	return false
}
