package app

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// ApplicationView is one mentor application as the API returns it.
type ApplicationView struct {
	Application domain.MentorApplication
}

// SubmitApplicationCommand is one POST /v1/mentor-applications.
type SubmitApplicationCommand struct {
	UserID  uuid.UUID
	Payload domain.ApplicationPayload
}

// SubmitApplication queues a mentor application. A user with an application
// already waiting gets a 409: the queue must not hold two for one person.
func (s *Service) SubmitApplication(ctx context.Context, cmd SubmitApplicationCommand) (ApplicationView, error) {
	now := s.clock.Now()
	var out ApplicationView

	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		u, err := s.users.GetByID(ctx, tx, cmd.UserID)
		if err != nil {
			return err
		}
		if !u.IsActive() {
			return domain.ErrUserNotActive
		}
		if err := cmd.Payload.Validate(); err != nil {
			return err
		}

		latest, err := s.apps.LatestForUser(ctx, tx, cmd.UserID)
		switch {
		case err == nil:
			if err := domain.CanApply(&latest); err != nil {
				return err
			}
		case errors.Is(err, domain.ErrApplicationNotFound):
			// First application.
		default:
			return err
		}

		app := domain.MentorApplication{
			ID:        s.ids.New(),
			UserID:    cmd.UserID,
			Payload:   cmd.Payload,
			State:     domain.ApplicationSubmitted,
			CreatedAt: now.UTC(),
		}
		if err := s.apps.Insert(ctx, tx, app); err != nil {
			return err
		}
		if err := s.appendEvent(ctx, tx, MentorApplicationSubmitted(s.ids.New(), app.ID, cmd.UserID, now)); err != nil {
			return err
		}
		out = ApplicationView{Application: app}
		return nil
	})
	if err != nil {
		return ApplicationView{}, Translate(err)
	}
	s.log.InfoContext(ctx, "identity: mentor application submitted",
		"application_id", out.Application.ID, "user_id", cmd.UserID)
	return out, nil
}

// MyApplication returns the caller's latest application, or a 404 when they
// never applied.
func (s *Service) MyApplication(ctx context.Context, userID uuid.UUID) (ApplicationView, error) {
	var out ApplicationView
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		app, err := s.apps.LatestForUser(ctx, tx, userID)
		if err != nil {
			return err
		}
		out = ApplicationView{Application: app}
		return nil
	})
	if err != nil {
		return ApplicationView{}, Translate(err)
	}
	return out, nil
}

// ListApplicationsQuery is the admin queue query.
type ListApplicationsQuery struct {
	State domain.ApplicationState
	After *Cursor
	Limit int
}

// ApplicationPage is one page of the admin queue.
type ApplicationPage struct {
	Items      []ApplicationView
	NextCursor *Cursor
}

// ListApplications returns the admin review queue, oldest first.
func (s *Service) ListApplications(ctx context.Context, q ListApplicationsQuery) (ApplicationPage, error) {
	if q.State == "" {
		q.State = domain.ApplicationSubmitted
	}
	if !q.State.Valid() {
		return ApplicationPage{}, Translate(domain.ErrApplicationStateInvalid)
	}
	limit := q.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	var out ApplicationPage
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		// One extra row tells us whether another page exists without a count.
		rows, err := s.apps.ListByState(ctx, tx, q.State, q.After, limit+1)
		if err != nil {
			return err
		}
		if len(rows) > limit {
			last := rows[limit-1]
			out.NextCursor = &Cursor{CreatedAt: last.CreatedAt, ID: last.ID}
			rows = rows[:limit]
		}
		out.Items = make([]ApplicationView, 0, len(rows))
		for _, a := range rows {
			out.Items = append(out.Items, ApplicationView{Application: a})
		}
		return nil
	})
	if err != nil {
		return ApplicationPage{}, Translate(err)
	}
	return out, nil
}

// DecideApplicationCommand is one admin approve or reject.
type DecideApplicationCommand struct {
	ApplicationID uuid.UUID
	ReviewerID    uuid.UUID
	Approve       bool
	Reason        string
}

// DecideApplication approves or rejects an application. Approval grants the
// mentor role, creates the mentor profile from the application payload and
// emits mentor.approved; rejection requires a reason. Every decision is audited.
func (s *Service) DecideApplication(ctx context.Context, cmd DecideApplicationCommand) (ApplicationView, error) {
	now := s.clock.Now()
	decision := domain.Decision{Approve: cmd.Approve, Reason: cmd.Reason}
	if err := decision.Validate(); err != nil {
		return ApplicationView{}, Translate(err)
	}

	var out ApplicationView
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		app, err := s.apps.Get(ctx, tx, cmd.ApplicationID)
		if err != nil {
			return err
		}
		decided, err := app.Decide(decision, cmd.ReviewerID, now)
		if err != nil {
			return err
		}
		won, err := s.apps.Decide(ctx, tx, decided)
		if err != nil {
			return err
		}
		if !won {
			// Another admin decided between our read and our write.
			return domain.ErrApplicationDecided
		}

		if cmd.Approve {
			if err := s.approveMentor(ctx, tx, app, now); err != nil {
				return err
			}
		}

		if err := s.audit.Record(ctx, tx, AuditEntry{
			ActorID:    cmd.ReviewerID,
			Action:     auditAction(cmd.Approve),
			TargetType: "mentor_application",
			TargetID:   app.ID,
			Meta: map[string]any{
				"userId": app.UserID.String(),
				"state":  string(decided.State),
				"reason": cmd.Reason,
			},
		}); err != nil {
			return err
		}

		out = ApplicationView{Application: decided}
		return nil
	})
	if err != nil {
		return ApplicationView{}, Translate(err)
	}
	s.log.InfoContext(ctx, "identity: mentor application decided",
		"application_id", cmd.ApplicationID, "approved", cmd.Approve, "reviewer_id", cmd.ReviewerID)
	return out, nil
}

// approveMentor applies the effects of an approval: the mentor role, the mentor
// profile built from the application payload, and the mentor.approved event.
func (s *Service) approveMentor(ctx context.Context, tx db.Tx, app domain.MentorApplication, now time.Time) error {
	if err := s.roles.Grant(ctx, tx, app.UserID, domain.RoleMentor); err != nil {
		return err
	}

	profile := domain.MentorProfile{
		UserID:             app.UserID,
		Kind:               app.Payload.Kind,
		Headline:           app.Payload.Headline,
		Bio:                app.Payload.Bio,
		YearsExperience:    app.Payload.YearsExperience,
		Company:            app.Payload.Company,
		Languages:          []string{string(domain.LocaleArabic)},
		VerificationLevel:  domain.VerificationEmail,
		Status:             domain.MentorApproved,
		MaxSessionsPerWeek: domain.DefaultSessionsPerWee,
	}
	if app.Payload.Level != nil {
		l := domain.MentorLevel(*app.Payload.Level)
		profile.Level = &l
	}
	profile.Topics = append(profile.Topics, app.Payload.Topics...)
	for _, raw := range app.Payload.TrackIDs {
		if id, err := uuid.Parse(raw); err == nil {
			profile.TrackIDs = append(profile.TrackIDs, id)
		}
	}

	// The profile may already exist if the applicant had one from an earlier
	// application; the upsert keeps its version chain intact.
	existing, err := s.profiles.GetMentor(ctx, tx, app.UserID)
	switch {
	case err == nil:
		profile.Version = existing.Version
		if _, err := s.profiles.UpsertMentor(ctx, tx, profile, existing.Version); err != nil {
			return err
		}
	case errors.Is(err, domain.ErrProfileNotFound):
		if _, err := s.profiles.UpsertMentor(ctx, tx, profile, 0); err != nil {
			return err
		}
	default:
		return err
	}

	// The status is set separately because the upsert does not write it: only a
	// decision may move a profile out of pending.
	if _, err := s.profiles.SetMentorStatus(ctx, tx, app.UserID, domain.MentorApproved); err != nil {
		return err
	}

	return s.appendEvent(ctx, tx, MentorApproved(s.ids.New(), app.ID, app.UserID, now))
}

func auditAction(approve bool) string {
	if approve {
		return "identity.mentor_application.approve"
	}
	return "identity.mentor_application.reject"
}
