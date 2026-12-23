package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/catalog/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/httpx"
)

// fakeTx runs the function with no transaction; the fakes ignore it.
type fakeTx struct{}

func (fakeTx) Run(ctx context.Context, fn func(context.Context, db.Tx) error) error {
	return fn(ctx, nil)
}

type fakeTracks struct {
	calls int
	rows  []domain.Track
}

func (f *fakeTracks) ListPublished(context.Context, db.Tx) ([]domain.Track, error) {
	f.calls++
	return f.rows, nil
}

type fakeSkills struct {
	calls int
	rows  []domain.Skill
}

func (f *fakeSkills) List(_ context.Context, _ db.Tx, _ *uuid.UUID, _ *string, _ int32) ([]domain.Skill, error) {
	f.calls++
	return f.rows, nil
}

func (f *fakeSkills) Get(_ context.Context, _ db.Tx, id uuid.UUID) (domain.Skill, error) {
	for _, s := range f.rows {
		if s.ID == id {
			return s, nil
		}
	}
	return domain.Skill{}, nil
}

type fakeRoles struct{ rows []domain.JobRole }

func (f *fakeRoles) List(context.Context, db.Tx, *uuid.UUID, *string, int32) ([]domain.JobRole, error) {
	return f.rows, nil
}

func (f *fakeRoles) Get(_ context.Context, _ db.Tx, id uuid.UUID) (domain.JobRole, error) {
	for _, r := range f.rows {
		if r.ID == id {
			return r, nil
		}
	}
	if len(f.rows) > 0 {
		return f.rows[0], nil
	}
	return domain.JobRole{}, errors.New("not found")
}

type fakeRoadmaps struct {
	calls int
	snap  domain.Published
	err   error
	list  []domain.PublishedSummary
}

func (f *fakeRoadmaps) ListPublished(context.Context, db.Tx, *uuid.UUID, *string, int32) ([]domain.PublishedSummary, error) {
	return f.list, nil
}

func (f *fakeRoadmaps) GetPublished(context.Context, db.Tx, uuid.UUID) (domain.Published, error) {
	f.calls++
	if f.err != nil {
		return domain.Published{}, f.err
	}
	return f.snap, nil
}

func newService() (*Service, *fakeTracks, *fakeSkills, *fakeRoadmaps) {
	tracks := &fakeTracks{rows: []domain.Track{{ID: uuid.New(), Slug: "backend"}}}
	skills := &fakeSkills{}
	roadmaps := &fakeRoadmaps{}
	return New(Deps{Tx: fakeTx{}, Tracks: tracks, Skills: skills, Roles: &fakeRoles{}, Roadmaps: roadmaps}), tracks, skills, roadmaps
}

func TestTracksAreCached(t *testing.T) {
	svc, tracks, _, _ := newService()
	ctx := context.Background()

	first, err := svc.Tracks(ctx)
	if err != nil {
		t.Fatalf("tracks: %v", err)
	}
	second, err := svc.Tracks(ctx)
	if err != nil {
		t.Fatalf("second tracks: %v", err)
	}
	if len(first) != 1 || len(second) != 1 {
		t.Fatalf("tracks = %d and %d, want 1", len(first), len(second))
	}
	if tracks.calls != 1 {
		t.Errorf("repository calls = %d, want 1", tracks.calls)
	}
}

func TestSkillsPages(t *testing.T) {
	svc, _, skills, _ := newService()
	skills.rows = []domain.Skill{{Slug: "a"}, {Slug: "b"}, {Slug: "c"}}

	page, err := svc.Skills(context.Background(), PageQuery{Limit: 2})
	if err != nil {
		t.Fatalf("skills: %v", err)
	}
	if len(page.Items) != 2 || page.NextCursor == nil {
		t.Fatalf("items = %d, next = %v, want 2 items and a cursor", len(page.Items), page.NextCursor)
	}

	var key cursorKey
	if err := httpx.DecodeCursor(*page.NextCursor, &key); err != nil {
		t.Fatalf("decode cursor: %v", err)
	}
	if key.Slug != "b" {
		t.Errorf("cursor slug = %q, want b", key.Slug)
	}

	// The last page has no cursor: the repository returns exactly the limit.
	skills.rows = nil
	last, err := svc.Skills(context.Background(), PageQuery{Limit: 2, Cursor: *page.NextCursor})
	if err != nil {
		t.Fatalf("second page: %v", err)
	}
	if len(last.Items) != 0 || last.NextCursor != nil {
		t.Errorf("last page = %d items, next = %v", len(last.Items), last.NextCursor)
	}
}

func TestInvalidCursorIsBadRequest(t *testing.T) {
	svc, _, _, _ := newService()
	_, err := svc.Skills(context.Background(), PageQuery{Cursor: "not-a-cursor"})
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Kind != apperr.KindValidation {
		t.Fatalf("err = %v, want a validation error", err)
	}
}

func TestRoadmapNotFound(t *testing.T) {
	svc, _, _, roadmaps := newService()
	roadmaps.err = domain.ErrRoadmapNotFound

	_, err := svc.Roadmap(context.Background(), uuid.New())
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Kind != apperr.KindNotFound {
		t.Fatalf("err = %v, want a not-found error", err)
	}

	// A failed load is not cached: the next call asks the repository again.
	roadmaps.err = nil
	roadmaps.snap = domain.Published{ID: uuid.New(), Version: 2}
	if _, err := svc.Roadmap(context.Background(), uuid.New()); err != nil {
		t.Fatalf("second call: %v", err)
	}
	if roadmaps.calls != 2 {
		t.Errorf("repository calls = %d, want 2", roadmaps.calls)
	}
}

func TestRoadmapIsCached(t *testing.T) {
	svc, _, _, roadmaps := newService()
	roadmaps.snap = domain.Published{ID: uuid.New(), Version: 3}
	id := uuid.New()

	for range 3 {
		if _, err := svc.Roadmap(context.Background(), id); err != nil {
			t.Fatalf("roadmap: %v", err)
		}
	}
	if roadmaps.calls != 1 {
		t.Errorf("repository calls = %d, want 1", roadmaps.calls)
	}
}

// bigSnapshot builds a published roadmap the size of a real one.
func bigSnapshot(stages, topics int) domain.Published {
	minutes := 45
	out := domain.Published{
		ID:          uuid.New(),
		TrackID:     uuid.New(),
		Slug:        "backend-basics",
		Title:       domain.LocalizedText{AR: "الأساسيات", EN: "Basics"},
		Summary:     domain.LocalizedText{AR: "ملخص", EN: "Summary"},
		Version:     4,
		PublishedAt: time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC),
		Stages:      make([]domain.Stage, 0, stages),
	}
	expiry := domain.ReviewExpiry(out.PublishedAt)
	out.ReviewExpiresAt = &expiry
	for s := range stages {
		stage := domain.Stage{
			ID:       uuid.New(),
			Position: s + 1,
			Title:    domain.LocalizedText{EN: "Stage"},
			Topics:   make([]domain.Topic, 0, topics),
		}
		for k := range topics {
			stage.Topics = append(stage.Topics, domain.Topic{
				ID:          uuid.New(),
				Position:    k + 1,
				Title:       domain.LocalizedText{AR: "موضوع", EN: "Topic"},
				Description: domain.LocalizedText{AR: "وصف", EN: "Description"},
				Outcome:     domain.LocalizedText{AR: "نتيجة", EN: "Outcome"},
				EstMinutes:  &minutes,
				SkillIDs:    []uuid.UUID{uuid.New(), uuid.New()},
				Resources: []domain.Resource{{
					Title: domain.LocalizedText{EN: "Docs"},
					URL:   "https://example.com/docs",
				}},
			})
		}
		out.Stages = append(out.Stages, stage)
	}
	return out
}

// BenchmarkSnapshotRead measures the published snapshot read path: a cache miss
// that loads one snapshot, and a cache hit that serves it from memory.
func BenchmarkSnapshotRead(b *testing.B) {
	ctx := context.Background()
	id := uuid.New()
	snap := bigSnapshot(5, 10)
	deps := Deps{Tx: fakeTx{}, Roadmaps: &fakeRoadmaps{snap: snap}}

	b.Run("cache_miss", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			svc := New(deps)
			if _, err := svc.Roadmap(ctx, id); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("cache_hit", func(b *testing.B) {
		svc := New(deps)
		if _, err := svc.Roadmap(ctx, id); err != nil {
			b.Fatal(err)
		}
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			if _, err := svc.Roadmap(ctx, id); err != nil {
				b.Fatal(err)
			}
		}
	})
}
