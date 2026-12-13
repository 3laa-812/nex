//go:build integration

package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/modules/catalog/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/ids"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

type fixture struct {
	pool     *db.Runner
	store    *Store
	ids      ids.V7
	trackID  uuid.UUID
	skillID  uuid.UUID
	reviewer uuid.UUID
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	pool := testkit.NewPostgres(t)
	f := &fixture{
		pool:     db.NewRunner(pool),
		store:    New(),
		ids:      ids.V7{},
		trackID:  uuid.MustParse("01930000-0000-7000-8000-000000000001"),
		skillID:  uuid.MustParse("01930000-0000-7000-8000-000000000002"),
		reviewer: uuid.MustParse("01930000-0000-7000-8000-000000000003"),
	}
	ctx := t.Context()
	_, err := pool.Exec(ctx, `
		INSERT INTO catalog.tracks (id, slug, name, family, status, position)
		VALUES ($1, 'backend', '{"ar":"باكن","en":"Backend"}', 'software', 'published', 1)`, f.trackID)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `
		INSERT INTO catalog.skills (id, track_id, slug, name, description)
		VALUES ($1, $2, 'http', '{"ar":"HTTP","en":"HTTP"}', '{"en":"The web protocol"}')`,
		f.skillID, f.trackID)
	require.NoError(t, err)
	return f
}

func (f *fixture) draft(t *testing.T) domain.Roadmap {
	t.Helper()
	minutes := 90
	return domain.Roadmap{
		ID:      f.ids.New(),
		TrackID: f.trackID,
		Slug:    "backend-basics",
		Title:   domain.LocalizedText{AR: "الأساسيات", EN: "Basics"},
		Summary: domain.LocalizedText{EN: "The first stage."},
		Status:  domain.RoadmapDraft,
		Version: 1,
		Stages: []domain.Stage{{
			ID:       f.ids.New(),
			Position: 1,
			Title:    domain.LocalizedText{EN: "Foundations"},
			Topics: []domain.Topic{{
				ID:          f.ids.New(),
				Position:    1,
				Title:       domain.LocalizedText{AR: "HTTP", EN: "HTTP"},
				Description: domain.LocalizedText{EN: "Requests and responses."},
				Outcome:     domain.LocalizedText{EN: "Read a request."},
				EstMinutes:  &minutes,
				SkillIDs:    []uuid.UUID{f.skillID},
				Resources: []domain.Resource{{
					Title: domain.LocalizedText{EN: "MDN"},
					URL:   "https://developer.mozilla.org",
				}},
			}},
		}},
	}
}

func TestRoadmapLifecycle(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()

	var created domain.Roadmap
	require.NoError(t, f.pool.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		created, err = f.store.Roadmaps.Create(ctx, tx, f.draft(t))
		return err
	}))
	require.Equal(t, domain.RoadmapDraft, created.Status)
	require.Len(t, created.Stages, 1)

	require.NoError(t, f.pool.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		page, err := f.store.Roadmaps.ListAdmin(ctx, tx, nil, nil, nil, 10)
		require.NoError(t, err)
		require.Len(t, page, 1)
		require.Equal(t, created.ID, page[0].ID)

		got, err := f.store.Roadmaps.Get(ctx, tx, created.ID)
		require.NoError(t, err)
		require.Equal(t, "HTTP", got.Stages[0].Topics[0].Title.EN)
		require.Equal(t, []uuid.UUID{f.skillID}, got.Stages[0].Topics[0].SkillIDs)
		require.Equal(t, created.Version, got.Version)
		return nil
	}))

	var submitted, published domain.Roadmap
	require.NoError(t, f.pool.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		submitted, err = f.store.Roadmaps.Submit(ctx, tx, created.ID, created.Version, f.reviewer)
		return err
	}))
	require.Equal(t, domain.RoadmapReview, submitted.Status)

	now := time.Date(2026, time.December, 10, 12, 0, 0, 0, time.UTC)
	require.NoError(t, f.pool.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		published, err = f.store.Roadmaps.Publish(ctx, tx, submitted.ID, submitted.Version, f.reviewer, now)
		return err
	}))
	require.Equal(t, domain.RoadmapPublished, published.Status)
	require.Equal(t, 1, published.CurrentVersion)
	require.NotNil(t, published.ReviewExpiresAt)

	require.NoError(t, f.pool.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		snap, err := f.store.Roadmaps.GetPublished(ctx, tx, published.ID)
		require.NoError(t, err)
		require.Equal(t, 1, snap.Version)
		require.Equal(t, now, snap.PublishedAt)
		require.Len(t, snap.Stages, 1)
		require.Equal(t, "Foundations", snap.Stages[0].Title.EN)

		list, err := f.store.Roadmaps.ListPublished(ctx, tx, nil, nil, 10)
		require.NoError(t, err)
		require.Len(t, list, 1)
		require.Equal(t, "backend-basics", list[0].Slug)
		return nil
	}))

	// A stale version is rejected.
	require.NoError(t, f.pool.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		_, err := f.store.Roadmaps.Submit(ctx, tx, published.ID, 1, f.reviewer)
		require.ErrorIs(t, err, domain.ErrInvalidState)
		return nil
	}))

	// Editing a published roadmap starts a new draft and leaves the snapshot.
	edited := published
	edited.Summary = domain.LocalizedText{EN: "A new summary."}
	require.NoError(t, f.pool.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		got, err := f.store.Roadmaps.Replace(ctx, tx, edited, published.Version)
		require.NoError(t, err)
		require.Equal(t, domain.RoadmapDraft, got.Status)
		require.Nil(t, got.ReviewedBy)

		snap, err := f.store.Roadmaps.GetPublished(ctx, tx, published.ID)
		require.NoError(t, err)
		require.Equal(t, 1, snap.Version)
		require.Equal(t, published.Summary.EN, snap.Summary.EN)
		return nil
	}))

	// A duplicate slug aborts its own transaction, so it runs separately.
	err := f.pool.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		_, err := f.store.Roadmaps.Create(ctx, tx, f.draft(t))
		return err
	})
	require.ErrorIs(t, err, domain.ErrSlugTaken)
}

func TestPublicReads(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()

	require.NoError(t, f.pool.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		tracks, err := f.store.Tracks.ListPublished(ctx, tx)
		require.NoError(t, err)
		require.Len(t, tracks, 1)
		require.Equal(t, "Backend", tracks[0].Name.EN)

		skills, err := f.store.Skills.List(ctx, tx, &f.trackID, nil, 10)
		require.NoError(t, err)
		require.Len(t, skills, 1)
		require.Equal(t, "http", skills[0].Slug)

		after := "http"
		empty, err := f.store.Skills.List(ctx, tx, &f.trackID, &after, 10)
		require.NoError(t, err)
		require.Empty(t, empty)
		return nil
	}))

	roleID := f.ids.New()
	pool := f.pool.Pool()
	_, err := pool.Exec(ctx, `
		INSERT INTO catalog.job_roles (id, track_id, slug, name, level)
		VALUES ($1, $2, 'junior-backend', '{"en":"Junior Backend"}', 'junior')`, roleID, f.trackID)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `
		INSERT INTO catalog.role_skills (role_id, skill_id, required_level, weight)
		VALUES ($1, $2, 2, 4)`, roleID, f.skillID)
	require.NoError(t, err)

	require.NoError(t, f.pool.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		roles, err := f.store.Roles.List(ctx, tx, &f.trackID, nil, 10)
		require.NoError(t, err)
		require.Len(t, roles, 1)
		require.Len(t, roles[0].Skills, 1)
		require.Equal(t, 2, roles[0].Skills[0].RequiredLevel)
		require.Equal(t, 4, roles[0].Skills[0].Weight)
		return nil
	}))
}

func TestRubricLifecycle(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()

	rubric := domain.Rubric{
		ID:      f.ids.New(),
		Slug:    "backend-mission",
		Title:   domain.LocalizedText{EN: "Backend mission"},
		Status:  domain.RubricDraft,
		Version: 1,
		Criteria: []domain.Criterion{{
			Key:     "api_design",
			Label:   domain.LocalizedText{EN: "API design"},
			SkillID: f.skillID,
			Weight:  4,
			Levels: []domain.Level{
				{Score: 0, Description: domain.LocalizedText{EN: "Missing"}},
				{Score: 1, Description: domain.LocalizedText{EN: "Aware"}},
				{Score: 2, Description: domain.LocalizedText{EN: "Working"}},
				{Score: 3, Description: domain.LocalizedText{EN: "Expert"}},
			},
		}},
	}
	require.NoError(t, rubric.Validate())

	var created domain.Rubric
	require.NoError(t, f.pool.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		created, err = f.store.Rubrics.Create(ctx, tx, rubric)
		return err
	}))
	require.Equal(t, 1, created.Version)

	updated := created
	updated.Title = domain.LocalizedText{EN: "Backend mission v2"}
	var stored domain.Rubric
	require.NoError(t, f.pool.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		stored, err = f.store.Rubrics.Update(ctx, tx, updated, created.UpdatedAt)
		return err
	}))
	require.Equal(t, "Backend mission v2", stored.Title.EN)

	// A stale edit is a conflict.
	require.NoError(t, f.pool.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		_, err := f.store.Rubrics.Update(ctx, tx, updated, created.UpdatedAt)
		require.ErrorIs(t, err, domain.ErrVersionConflict)
		return nil
	}))

	var published domain.Rubric
	require.NoError(t, f.pool.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		published, err = f.store.Rubrics.Publish(ctx, tx, stored.ID)
		return err
	}))
	require.Equal(t, domain.RubricPublished, published.Status)

	// A published rubric never changes.
	require.NoError(t, f.pool.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		_, err := f.store.Rubrics.Publish(ctx, tx, published.ID)
		require.ErrorIs(t, err, domain.ErrRubricImmutable)
		_, err = f.store.Rubrics.Update(ctx, tx, published, published.UpdatedAt)
		require.ErrorIs(t, err, domain.ErrRubricImmutable)
		return nil
	}))

	// The next version of the same slug is 2.
	require.NoError(t, f.pool.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		next, err := f.store.Rubrics.NextVersion(ctx, tx, "backend-mission")
		require.NoError(t, err)
		require.Equal(t, 2, next)

		list, err := f.store.Rubrics.List(ctx, tx, nil, nil, nil, 10)
		require.NoError(t, err)
		require.Len(t, list, 1)

		_, err = f.store.Rubrics.Get(ctx, tx, uuid.New())
		require.True(t, errors.Is(err, domain.ErrRubricNotFound))
		return nil
	}))
}
