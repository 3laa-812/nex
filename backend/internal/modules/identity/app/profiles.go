package app

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// StudentProfileView is GET /v1/me/student-profile: the profile plus the ETag
// version a PUT must echo back.
type StudentProfileView struct {
	Profile domain.StudentProfile
	// Version is the ETag source: the client sends it as If-Match.
	Version int
}

// GetStudentProfile returns the caller's student profile. A student who has not
// started onboarding gets an empty profile at version 0, not a 404: the client
// then renders the form instead of handling a missing resource.
func (s *Service) GetStudentProfile(ctx context.Context, userID uuid.UUID) (StudentProfileView, error) {
	var out StudentProfileView
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		p, err := s.profiles.GetStudent(ctx, tx, userID)
		switch {
		case err == nil:
			out = StudentProfileView{Profile: p, Version: p.Version}
			return nil
		case errors.Is(err, domain.ErrProfileNotFound):
			out = StudentProfileView{Profile: domain.StudentProfile{UserID: userID, Version: 0}, Version: 0}
			return nil
		default:
			return err
		}
	})
	if err != nil {
		return StudentProfileView{}, Translate(err)
	}
	return out, nil
}

// PutStudentProfileCommand is one PUT /v1/me/student-profile. The body is a
// full replacement, so every field is present (nil clears it).
type PutStudentProfileCommand struct {
	UserID uuid.UUID
	Edit   domain.StudentProfileEdit
	// ExpectedVersion is the If-Match value. Zero means "no row yet".
	ExpectedVersion int
}

// PutStudentProfile replaces the student profile. A stale version is a 412.
func (s *Service) PutStudentProfile(ctx context.Context, cmd PutStudentProfileCommand) (StudentProfileView, error) {
	now := s.clock.Now()
	var out StudentProfileView

	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		u, err := s.users.GetByID(ctx, tx, cmd.UserID)
		if err != nil {
			return err
		}
		if !u.IsActive() {
			return domain.ErrUserNotActive
		}

		current, err := s.profiles.GetStudent(ctx, tx, cmd.UserID)
		switch {
		case err == nil:
			// An existing row: the caller must be editing the version they read.
		case errors.Is(err, domain.ErrProfileNotFound):
			current = domain.StudentProfile{UserID: cmd.UserID, Version: 0}
		default:
			return err
		}

		next, err := current.Apply(cmd.Edit)
		if err != nil {
			return err
		}
		next.UserID = cmd.UserID

		saved, err := s.profiles.UpsertStudent(ctx, tx, next, cmd.ExpectedVersion)
		if err != nil {
			return err
		}
		if err := s.appendEvent(ctx, tx, ProfileUpdated(s.ids.New(), cmd.UserID, ProfileKindStudent, saved.Version, now)); err != nil {
			return err
		}
		out = StudentProfileView{Profile: saved, Version: saved.Version}
		return nil
	})
	if err != nil {
		return StudentProfileView{}, Translate(err)
	}
	return out, nil
}

// PublicUser is the minimal identity data a public proof profile needs.
type PublicUser struct {
	UserID      uuid.UUID
	Handle      string
	DisplayName string
	Headline    string
}

// PublicUserByHandle resolves a handle to its owner. Used by the evidence
// module for the public proof profile; a missing or invalid handle is a 404.
func (s *Service) PublicUserByHandle(ctx context.Context, raw string) (PublicUser, error) {
	h, err := domain.ParseHandle(raw)
	if err != nil {
		return PublicUser{}, Translate(err)
	}
	var out PublicUser
	err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		u, err := s.users.GetByHandle(ctx, tx, h)
		if err != nil {
			return err
		}
		// A suspended or deleted account has no public profile (domain rules §2).
		if u.Status != domain.StatusActive || u.Handle == nil {
			return domain.ErrUserNotFound
		}
		out.UserID = u.ID
		if u.Handle != nil {
			out.Handle = u.Handle.String()
		} else {
			out.Handle = string(h)
		}
		out.DisplayName = u.DisplayName
		// A headline is optional: an approved mentor profile carries one, a
		// student profile does not. Pending or rejected profiles stay private.
		if mp, err := s.profiles.GetMentor(ctx, tx, u.ID); err == nil && mp.Status == domain.MentorApproved {
			out.Headline = mp.Headline
		}
		return nil
	})
	if err != nil {
		return PublicUser{}, Translate(err)
	}
	return out, nil
}

// MentorProfileView is GET /v1/me/mentor-profile.
type MentorProfileView struct {
	Profile domain.MentorProfile
	Version int
}

// GetMentorProfile returns the caller's mentor profile. Only a user with the
// mentor role has one; anyone else gets a 404 rather than an empty document,
// because a mentor profile is not something a student is filling in.
func (s *Service) GetMentorProfile(ctx context.Context, userID uuid.UUID) (MentorProfileView, error) {
	var out MentorProfileView
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		roles, err := s.roles.List(ctx, tx, userID)
		if err != nil {
			return err
		}
		if !hasRole(roles, domain.RoleMentor) {
			return domain.ErrProfileNotFound
		}
		p, err := s.profiles.GetMentor(ctx, tx, userID)
		if err != nil {
			return err
		}
		out = MentorProfileView{Profile: p, Version: p.Version}
		return nil
	})
	if err != nil {
		return MentorProfileView{}, Translate(err)
	}
	return out, nil
}

// PutMentorProfileCommand is one PUT /v1/me/mentor-profile.
type PutMentorProfileCommand struct {
	UserID          uuid.UUID
	Edit            domain.MentorProfileEdit
	ExpectedVersion int
}

// PutMentorProfile replaces the mentor profile. A mentor may edit their own
// profile; status and verification level stay under admin control.
func (s *Service) PutMentorProfile(ctx context.Context, cmd PutMentorProfileCommand) (MentorProfileView, error) {
	now := s.clock.Now()
	var out MentorProfileView

	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		roles, err := s.roles.List(ctx, tx, cmd.UserID)
		if err != nil {
			return err
		}
		if !hasRole(roles, domain.RoleMentor) {
			return domain.ErrProfileNotFound
		}

		current, err := s.profiles.GetMentor(ctx, tx, cmd.UserID)
		if err != nil {
			return err
		}
		next, err := current.Apply(cmd.Edit)
		if err != nil {
			return err
		}
		next.UserID = cmd.UserID

		saved, err := s.profiles.UpsertMentor(ctx, tx, next, cmd.ExpectedVersion)
		if err != nil {
			return err
		}
		if err := s.appendEvent(ctx, tx, ProfileUpdated(s.ids.New(), cmd.UserID, ProfileKindMentor, saved.Version, now)); err != nil {
			return err
		}
		out = MentorProfileView{Profile: saved, Version: saved.Version}
		return nil
	})
	if err != nil {
		return MentorProfileView{}, Translate(err)
	}
	return out, nil
}
