package jobs

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/catalog/adapters/postgres"
	"github.com/3laa-812/nex/backend/internal/modules/catalog/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

type fakeTx struct{}

func (fakeTx) Run(ctx context.Context, fn func(context.Context, db.Tx) error) error {
	return fn(ctx, nil)
}

type fakeExpired struct {
	rows  []postgres.ExpiredRoadmap
	calls int
}

func (f *fakeExpired) ListReviewExpired(_ context.Context, _ db.Tx, after *uuid.UUID, limit int32) ([]postgres.ExpiredRoadmap, error) {
	f.calls++
	out := make([]postgres.ExpiredRoadmap, 0, len(f.rows))
	for _, row := range f.rows {
		if after != nil && row.ID.String() <= after.String() {
			continue
		}
		if len(out) == int(limit) {
			break
		}
		out = append(out, row)
	}
	return out, nil
}

func TestReviewExpiryReportsExpired(t *testing.T) {
	repo := &fakeExpired{rows: []postgres.ExpiredRoadmap{
		{ID: uuid.MustParse("01930000-0000-7000-8000-000000000001"), Slug: "a"},
		{ID: uuid.MustParse("01930000-0000-7000-8000-000000000002"), Slug: "b"},
	}}
	worker := NewReviewExpiry(fakeTx{}, repo, nil)

	n, err := worker.Flag(context.Background())
	if err != nil {
		t.Fatalf("flag: %v", err)
	}
	if n != 2 {
		t.Errorf("expired = %d, want 2", n)
	}

	// A second run reports them again: the scan changes no state.
	if n, err := worker.Flag(context.Background()); err != nil || n != 2 {
		t.Errorf("second run = %d, %v, want 2, nil", n, err)
	}
}

type fakeSnapshots struct {
	rows  []postgres.PublishedSnapshot
	calls int
}

func (f *fakeSnapshots) ListPublishedSnapshots(_ context.Context, _ db.Tx, after *uuid.UUID, limit int32) ([]postgres.PublishedSnapshot, error) {
	f.calls++
	out := make([]postgres.PublishedSnapshot, 0, len(f.rows))
	for _, row := range f.rows {
		if after != nil && row.RoadmapID.String() <= after.String() {
			continue
		}
		if len(out) == int(limit) {
			break
		}
		out = append(out, row)
	}
	return out, nil
}

func TestLinksCheckCountsDeadLinks(t *testing.T) {
	dead := "https://example.com/dead"
	repo := &fakeSnapshots{rows: []postgres.PublishedSnapshot{{
		RoadmapID: uuid.New(),
		Slug:      "backend-basics",
		Stages: []domain.Stage{{
			Topics: []domain.Topic{{
				ID: uuid.New(),
				Resources: []domain.Resource{
					{URL: "https://example.com/ok"},
					{URL: dead},
				},
			}},
		}},
	}}}
	worker := NewLinksCheck(fakeTx{}, repo, nil, nil).WithChecker(func(_ context.Context, url string) error {
		if url == dead {
			return errors.New("status 404")
		}
		return nil
	})

	checked, gone, err := worker.Check(context.Background())
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if checked != 2 || gone != 1 {
		t.Errorf("checked = %d, dead = %d, want 2 and 1", checked, gone)
	}
}
