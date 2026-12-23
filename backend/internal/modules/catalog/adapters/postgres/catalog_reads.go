package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	catalogdb "github.com/3laa-812/nex/backend/internal/modules/catalog/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/catalog/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Tracks reads the published track list.
type Tracks struct{}

// ListPublished returns every published track in author order.
func (r *Tracks) ListPublished(ctx context.Context, tx db.Tx) ([]domain.Track, error) {
	rows, err := q(tx).ListPublishedTracks(ctx)
	if err != nil {
		return nil, fmt.Errorf("catalog: list tracks: %w", err)
	}
	out := make([]domain.Track, 0, len(rows))
	for _, row := range rows {
		track, err := toTrack(row)
		if err != nil {
			return nil, err
		}
		out = append(out, track)
	}
	return out, nil
}

// Skills reads skills, keyset paginated by slug.
type Skills struct{}

// List returns one page. Pass limit+1 to learn whether another page exists.
func (r *Skills) List(ctx context.Context, tx db.Tx, trackID *uuid.UUID, afterSlug *string, limit int32) ([]domain.Skill, error) {
	rows, err := q(tx).ListSkills(ctx, catalogdb.ListSkillsParams{
		TrackID:   trackID,
		AfterSlug: afterSlug,
		Lim:       limit,
	})
	if err != nil {
		return nil, fmt.Errorf("catalog: list skills: %w", err)
	}
	out := make([]domain.Skill, 0, len(rows))
	for _, row := range rows {
		skill, err := toSkill(row)
		if err != nil {
			return nil, err
		}
		out = append(out, skill)
	}
	return out, nil
}

// Get returns one skill by id.
func (r *Skills) Get(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Skill, error) {
	row, err := q(tx).GetSkill(ctx, id)
	if err != nil {
		return domain.Skill{}, fmt.Errorf("catalog: get skill: %w", err)
	}
	return toSkill(row)
}

// Roles reads target job roles with their role skills.
type Roles struct{}

// List returns one page of roles, each with its skills. Pass limit+1 to learn
// whether another page exists.
func (r *Roles) List(ctx context.Context, tx db.Tx, trackID *uuid.UUID, afterSlug *string, limit int32) ([]domain.JobRole, error) {
	rows, err := q(tx).ListJobRoles(ctx, catalogdb.ListJobRolesParams{
		TrackID:   trackID,
		AfterSlug: afterSlug,
		Lim:       limit,
	})
	if err != nil {
		return nil, fmt.Errorf("catalog: list job roles: %w", err)
	}
	out := make([]domain.JobRole, 0, len(rows))
	ids := make([]uuid.UUID, 0, len(rows))
	index := make(map[uuid.UUID]int, len(rows))
	for _, row := range rows {
		name, err := decodeText(row.Name)
		if err != nil {
			return nil, err
		}
		index[row.ID] = len(out)
		ids = append(ids, row.ID)
		out = append(out, domain.JobRole{
			ID:      row.ID,
			TrackID: row.TrackID,
			Slug:    row.Slug,
			Name:    name,
			Level:   domain.RoleLevel(row.Level),
			Skills:  []domain.RoleSkill{},
		})
	}
	if len(ids) == 0 {
		return out, nil
	}
	links, err := q(tx).ListRoleSkills(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("catalog: list role skills: %w", err)
	}
	for _, link := range links {
		i, ok := index[link.RoleID]
		if !ok {
			continue
		}
		out[i].Skills = append(out[i].Skills, domain.RoleSkill{
			SkillID:       link.SkillID,
			RequiredLevel: int(link.RequiredLevel),
			Weight:        int(link.Weight),
		})
	}
	return out, nil
}

// Get returns one job role with its skills.
func (r *Roles) Get(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.JobRole, error) {
	row, err := q(tx).GetJobRole(ctx, id)
	if err != nil {
		return domain.JobRole{}, fmt.Errorf("catalog: get job role: %w", err)
	}
	name, err := decodeText(row.Name)
	if err != nil {
		return domain.JobRole{}, err
	}
	out := domain.JobRole{
		ID:      row.ID,
		TrackID: row.TrackID,
		Slug:    row.Slug,
		Name:    name,
		Level:   domain.RoleLevel(row.Level),
		Skills:  []domain.RoleSkill{},
	}
	links, err := q(tx).ListRoleSkills(ctx, []uuid.UUID{id})
	if err != nil {
		return domain.JobRole{}, fmt.Errorf("catalog: list role skills: %w", err)
	}
	for _, link := range links {
		out.Skills = append(out.Skills, domain.RoleSkill{
			SkillID:       link.SkillID,
			RequiredLevel: int(link.RequiredLevel),
			Weight:        int(link.Weight),
		})
	}
	return out, nil
}
