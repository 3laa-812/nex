package app

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/evidence/domain"
	identityapp "github.com/3laa-812/nex/backend/internal/modules/identity/app"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// IdentityReader resolves a handle to its owner for the public profile.
type IdentityReader interface {
	PublicUserByHandle(ctx context.Context, handle string) (identityapp.PublicUser, error)
}

// SkillReader reads skill names for the public profile.
type SkillReader interface {
	Skill(ctx context.Context, id uuid.UUID) (SkillInfo, error)
}

// SkillInfo is the minimal skill data the public profile needs.
type SkillInfo struct {
	ID   uuid.UUID
	Name string
}

// PublicProfile is the assembled proof profile.
type PublicProfile struct {
	Handle   string
	Name     string
	Headline string
	Skills   []PublicSkill
}

// PublicSkill is one skill row of a proof profile.
type PublicSkill struct {
	ID              uuid.UUID
	Name            string
	Confidence      string
	ProcessVerified bool
	EvidenceCount   int
	LastEvidenceAt  *time.Time
}

// GetMyEvidence returns the caller's evidence rows, newest first.
func (s *Service) GetMyEvidence(ctx context.Context, userID uuid.UUID) ([]domain.Item, error) {
	var out []domain.Item
	err := s.opts.Tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		items, err := s.opts.Confidence.ListEvidenceByStudent(ctx, tx, userID)
		if err != nil {
			return err
		}
		out = items
		return nil
	})
	if err != nil {
		return nil, apperr.Wrap(apperr.KindInternal, "internal_error", "evidence read failed", err)
	}
	return out, nil
}

// GetSkillConfidence returns the caller's confidence projection.
func (s *Service) GetSkillConfidence(ctx context.Context, userID uuid.UUID) ([]domain.ConfidenceState, error) {
	var out []domain.ConfidenceState
	err := s.opts.Tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		states, err := s.opts.Confidence.ListStudentConfidence(ctx, tx, userID)
		if err != nil {
			return err
		}
		out = states
		return nil
	})
	if err != nil {
		return nil, apperr.Wrap(apperr.KindInternal, "internal_error", "confidence read failed", err)
	}
	return out, nil
}

// PatchProfileVisibility updates the caller's visibility preference.
func (s *Service) PatchProfileVisibility(ctx context.Context, userID uuid.UUID, visibility domain.Visibility, hidden []uuid.UUID) (domain.ProfileSettings, error) {
	if !visibility.Valid() {
		return domain.ProfileSettings{}, apperr.BadRequest("visibility must be private, link or public")
	}
	if hidden == nil {
		hidden = []uuid.UUID{}
	}
	var out domain.ProfileSettings
	err := s.opts.Tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		settings, err := s.opts.Confidence.UpsertProfileSettings(ctx, tx, domain.ProfileSettings{
			StudentID:      userID,
			Visibility:     visibility,
			HiddenSkillIDs: hidden,
		})
		if err != nil {
			return err
		}
		out = settings
		return nil
	})
	if err != nil {
		return domain.ProfileSettings{}, apperr.Wrap(apperr.KindInternal, "internal_error", "visibility update failed", err)
	}
	return out, nil
}

// GetProfileSettings returns the caller's visibility preference, defaulting to
// private when no row exists.
func (s *Service) GetProfileSettings(ctx context.Context, userID uuid.UUID) (domain.ProfileSettings, error) {
	var out domain.ProfileSettings
	err := s.opts.Tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		settings, err := s.opts.Confidence.GetProfileSettings(ctx, tx, userID)
		switch {
		case err == nil:
			out = settings
			return nil
		case errors.Is(err, domain.ErrProfileSettingsNotFound):
			out = domain.ProfileSettings{StudentID: userID, Visibility: domain.VisibilityPrivate, HiddenSkillIDs: []uuid.UUID{}}
			return nil
		default:
			return err
		}
	})
	if err != nil {
		return domain.ProfileSettings{}, apperr.Wrap(apperr.KindInternal, "internal_error", "visibility read failed", err)
	}
	return out, nil
}

// GetPublicProfile assembles a public proof profile for a handle. A private
// profile is reported as not found so no existence leaks.
func (s *Service) GetPublicProfile(ctx context.Context, handle string) (PublicProfile, error) {
	if s.opts.Identity == nil {
		return PublicProfile{}, apperr.Wrap(apperr.KindInternal, "internal_error", "identity reader is not configured", nil)
	}
	user, err := s.opts.Identity.PublicUserByHandle(ctx, handle)
	if err != nil {
		return PublicProfile{}, err
	}
	settings, err := s.GetProfileSettings(ctx, user.UserID)
	if err != nil {
		return PublicProfile{}, err
	}
	if settings.Visibility == domain.VisibilityPrivate {
		return PublicProfile{}, apperr.NotFound("profile not found")
	}
	states, err := s.GetSkillConfidence(ctx, user.UserID)
	if err != nil {
		return PublicProfile{}, err
	}
	hidden := map[uuid.UUID]bool{}
	for _, id := range settings.HiddenSkillIDs {
		hidden[id] = true
	}
	evidence, err := s.GetMyEvidence(ctx, user.UserID)
	if err != nil {
		return PublicProfile{}, err
	}
	counts := map[uuid.UUID]int{}
	last := map[uuid.UUID]time.Time{}
	processVerified := map[uuid.UUID]bool{}
	for _, it := range evidence {
		counts[it.SkillID]++
		if _, ok := last[it.SkillID]; !ok {
			last[it.SkillID] = it.OccurredAt.UTC()
		}
		if it.SubmissionID != nil {
			processVerified[it.SkillID] = true
		}
	}
	out := PublicProfile{
		Handle:   user.Handle,
		Name:     user.DisplayName,
		Headline: user.Headline,
		Skills:   []PublicSkill{},
	}
	for _, st := range states {
		if hidden[st.SkillID] {
			continue
		}
		name := ""
		if s.opts.Skills != nil {
			if info, err := s.opts.Skills.Skill(ctx, st.SkillID); err == nil {
				name = info.Name
			}
		}
		conf := string(st.Confidence)
		if conf == "" {
			conf = "none"
		}
		// map low/medium/high; none when no confidence row (not here)
		skill := PublicSkill{
			ID:              st.SkillID,
			Name:            name,
			Confidence:      conf,
			ProcessVerified: processVerified[st.SkillID],
			EvidenceCount:   counts[st.SkillID],
		}
		if v, ok := last[st.SkillID]; ok {
			vv := v
			skill.LastEvidenceAt = &vv
		}
		out.Skills = append(out.Skills, skill)
	}
	// include skills with evidence but no confidence row
	for skillID := range counts {
		if hidden[skillID] {
			continue
		}
		// skip if already in states
		found := false
		for _, st := range states {
			if st.SkillID == skillID {
				found = true
				break
			}
		}
		if found {
			continue
		}
		name := ""
		if s.opts.Skills != nil {
			if info, err := s.opts.Skills.Skill(ctx, skillID); err == nil {
				name = info.Name
			}
		}
		skill := PublicSkill{
			ID:              skillID,
			Name:            name,
			Confidence:      "none",
			ProcessVerified: processVerified[skillID],
			EvidenceCount:   counts[skillID],
		}
		if v, ok := last[skillID]; ok {
			vv := v
			skill.LastEvidenceAt = &vv
		}
		out.Skills = append(out.Skills, skill)
	}
	return out, nil
}
