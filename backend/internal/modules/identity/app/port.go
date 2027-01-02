package app

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// UserView is the account as other modules and the API see it. It carries no
// password material and no token state, so it is safe to cache and to log.
type UserView struct {
	ID          uuid.UUID
	Email       string
	DisplayName string
	Handle      *string
	Locale      domain.Locale
	Timezone    string
	AvatarID    *uuid.UUID
	Status      domain.Status
	Roles       []domain.Role
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// HasRole reports whether the user holds role.
func (v UserView) HasRole(role domain.Role) bool {
	for _, r := range v.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// PublicProfile is the part of an account any other module may show: what a
// Proof Profile header needs and nothing more.
type PublicProfile struct {
	ID          uuid.UUID
	Handle      string
	DisplayName string
	AvatarID    *uuid.UUID
	Locale      domain.Locale
}

// MentorCard is the mentor summary the search index and the booking flow need.
// It is built from an approved mentor profile only.
type MentorCard struct {
	UserID            uuid.UUID
	Handle            *string
	DisplayName       string
	Headline          string
	Kind              domain.MentorKind
	Level             *domain.MentorLevel
	Company           *string
	Topics            []string
	Languages         []string
	TrackIDs          []uuid.UUID
	VerificationLevel domain.VerificationLevel
}

// Directory is the identity module's public port (backend design §4). Other
// modules call these reads during their own request; they never touch the
// identity schema.
type Directory interface {
	// Get returns one account with its roles.
	Get(ctx context.Context, id uuid.UUID) (UserView, error)
	// GetPublic returns the public slice of an account by handle. It returns
	// domain.ErrUserNotFound for a suspended or deleted account, so a caller
	// cannot tell "gone" from "hidden".
	GetPublic(ctx context.Context, handle domain.Handle) (PublicProfile, error)
	// HasRole answers an authorisation question without loading the account.
	HasRole(ctx context.Context, id uuid.UUID, role domain.Role) (bool, error)
	// MentorCards returns the approved mentors among ids, in the order given,
	// skipping ids that are not approved mentors.
	MentorCards(ctx context.Context, ids []uuid.UUID) ([]MentorCard, error)
	// DisplayNames returns the names of the active accounts among ids, in one query.
	DisplayNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error)
}

// DirectoryService implements Directory over the module's repositories.
type DirectoryService struct {
	tx    db.TxRunner
	users UserRepository
	roles RoleRepository
	prof  ProfileRepository
}

// NewDirectory returns the read-side port. It is separate from Service so the
// write use cases and the cross-module reads can be wired independently.
func NewDirectory(tx db.TxRunner, users UserRepository, roles RoleRepository, prof ProfileRepository) *DirectoryService {
	return &DirectoryService{tx: tx, users: users, roles: roles, prof: prof}
}

// Get implements Directory.
func (d *DirectoryService) Get(ctx context.Context, id uuid.UUID) (UserView, error) {
	var out UserView
	err := d.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		u, err := d.users.GetByID(ctx, tx, id)
		if err != nil {
			return err
		}
		roles, err := d.roles.List(ctx, tx, id)
		if err != nil {
			return err
		}
		out = toUserView(u, roles)
		return nil
	})
	if err != nil {
		return UserView{}, Translate(err)
	}
	return out, nil
}

// DisplayNames implements Directory.
func (d *DirectoryService) DisplayNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	if len(ids) == 0 {
		return map[uuid.UUID]string{}, nil
	}
	var out map[uuid.UUID]string
	err := d.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		out, err = d.users.DisplayNames(ctx, tx, ids)
		return err
	})
	if err != nil {
		return nil, Translate(err)
	}
	return out, nil
}

// GetPublic implements Directory.
func (d *DirectoryService) GetPublic(ctx context.Context, handle domain.Handle) (PublicProfile, error) {
	var out PublicProfile
	err := d.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		u, err := d.users.GetByHandle(ctx, tx, handle)
		if err != nil {
			return err
		}
		// A suspended or deleted account has no public profile (domain rules §2).
		if u.Status != domain.StatusActive || u.Handle == nil {
			return domain.ErrUserNotFound
		}
		out = PublicProfile{
			ID:          u.ID,
			Handle:      u.Handle.String(),
			DisplayName: u.DisplayName,
			AvatarID:    u.AvatarMediaID,
			Locale:      u.Locale,
		}
		return nil
	})
	if err != nil {
		return PublicProfile{}, Translate(err)
	}
	return out, nil
}

// HasRole implements Directory.
func (d *DirectoryService) HasRole(ctx context.Context, id uuid.UUID, role domain.Role) (bool, error) {
	var has bool
	err := d.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		roles, err := d.roles.List(ctx, tx, id)
		if err != nil {
			return err
		}
		for _, r := range roles {
			if r == role {
				has = true
				return nil
			}
		}
		return nil
	})
	if err != nil {
		return false, Translate(err)
	}
	return has, nil
}

// MentorCards implements Directory.
func (d *DirectoryService) MentorCards(ctx context.Context, ids []uuid.UUID) ([]MentorCard, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var out []MentorCard
	err := d.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		for _, id := range ids {
			u, err := d.users.GetByID(ctx, tx, id)
			if err != nil {
				if isNotFound(err) {
					continue
				}
				return err
			}
			p, err := d.prof.GetMentor(ctx, tx, id)
			if err != nil {
				if isNotFound(err) {
					continue
				}
				return err
			}
			if p.Status != domain.MentorApproved || u.Status != domain.StatusActive {
				continue
			}
			card := MentorCard{
				UserID:            u.ID,
				DisplayName:       u.DisplayName,
				Headline:          p.Headline,
				Kind:              p.Kind,
				Level:             p.Level,
				Company:           p.PublicCompany(),
				Topics:            p.Topics,
				Languages:         p.Languages,
				TrackIDs:          p.TrackIDs,
				VerificationLevel: p.VerificationLevel,
			}
			if u.Handle != nil {
				h := u.Handle.String()
				card.Handle = &h
			}
			out = append(out, card)
		}
		return nil
	})
	if err != nil {
		return nil, Translate(err)
	}
	return out, nil
}

func toUserView(u domain.User, roles []domain.Role) UserView {
	v := UserView{
		ID:          u.ID,
		Email:       u.Email,
		DisplayName: u.DisplayName,
		Locale:      u.Locale,
		Timezone:    u.Timezone,
		AvatarID:    u.AvatarMediaID,
		Status:      u.Status,
		Roles:       roles,
		CreatedAt:   u.CreatedAt,
		UpdatedAt:   u.UpdatedAt,
	}
	if u.Handle != nil {
		h := u.Handle.String()
		v.Handle = &h
	}
	return v
}

func isNotFound(err error) bool {
	return errors.Is(err, domain.ErrUserNotFound) || errors.Is(err, domain.ErrProfileNotFound)
}
