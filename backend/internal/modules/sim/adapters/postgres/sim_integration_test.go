//go:build integration

package postgres

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	simapp "github.com/3laa-812/nex/backend/internal/modules/sim/app"
	"github.com/3laa-812/nex/backend/internal/modules/sim/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

func TestSimulationScriptReflectionAndCareerFit(t *testing.T) {
	pool := testkit.NewPostgres(t)
	store := NewStore(pool)
	runner := db.NewRunner(pool)
	svc := simapp.NewService(store, store, nil, simapp.Options{
		Tx: runner, Events: NewEventAppender(),
	})
	ctx := context.Background()

	simID, s1, s2, s3 := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	trackID := uuid.New()
	_, err := pool.Exec(ctx, `
INSERT INTO catalog.tracks (id, slug, name, family, status, position)
VALUES ($1, 'sim-track', '{"en":"Sim track"}'::jsonb, 'software', 'published', 99)`, trackID)
	if err != nil {
		t.Fatalf("insert track: %v", err)
	}
	_, err = pool.Exec(ctx, `
INSERT INTO sim.simulations (id, slug, track_id, title, summary, status, version, situation, difficulty, duration_min)
VALUES ($1, 'sim-test', $2, '{"en":"Sim"}'::jsonb, '{"en":"Summary"}'::jsonb, 'published', 1, 'debugging', 1, 15)`, simID, trackID)
	if err != nil {
		t.Fatalf("insert simulation: %v", err)
	}
	_, err = pool.Exec(ctx, `
INSERT INTO sim.simulation_steps (id, simulation_id, position, prompt, options, skill_weights, terminal, next) VALUES
 ($1, $4, 1, '{"en":"First"}'::jsonb, '[{"id":"a","label":{"en":"A"}},{"id":"b","label":{"en":"B"}}]'::jsonb, '{}'::jsonb, false, $5::jsonb),
 ($2, $4, 2, '{"en":"Second"}'::jsonb, '[{"id":"x","label":{"en":"X"}}]'::jsonb, '{}'::jsonb, true, '{}'::jsonb),
 ($3, $4, 3, '{"en":"Third"}'::jsonb, '[{"id":"y","label":{"en":"Y"}}]'::jsonb, '{}'::jsonb, true, '{}'::jsonb)`,
		s1, s2, s3, simID, `{"a":"`+s2.String()+`","b":"`+s3.String()+`"}`)
	if err != nil {
		t.Fatalf("insert steps: %v", err)
	}

	userID := uuid.New()
	for i := 0; i < domain.MinimumCareerFitRuns; i++ {
		run, err := svc.CreateRun(ctx, userID, simID)
		if err != nil {
			t.Fatalf("CreateRun %d: %v", i, err)
		}
		if run.SimVersion != 1 || run.Status != domain.RunInProgress {
			t.Fatalf("run = %+v", run)
		}
		if _, err := svc.SubmitStep(ctx, userID, run.ID, "k1", "bad"); err == nil || !strings.Contains(err.Error(), "invalid choice") {
			t.Fatalf("invalid choice err = %v", err)
		}
		if _, err := svc.SubmitStep(ctx, userID, run.ID, "k1", "b"); err != nil {
			t.Fatalf("SubmitStep first: %v", err)
		}
		// Idempotent replay returns the same step.
		replay, err := svc.SubmitStep(ctx, userID, run.ID, "k1", "b")
		if err != nil || replay.StepID != s1 {
			t.Fatalf("replay = %+v err=%v", replay, err)
		}
		if _, err := svc.SubmitStep(ctx, userID, run.ID, "k2", "y"); err != nil {
			t.Fatalf("SubmitStep terminal: %v", err)
		}
		done, err := svc.GetRun(ctx, userID, run.ID)
		if err != nil {
			t.Fatalf("GetRun: %v", err)
		}
		if done.Status != domain.RunCompleted || done.CompletedAt == nil {
			t.Fatalf("run not auto-completed: %+v", done)
		}
		if i == 0 {
			// Completing early on a new run is rejected.
			open, err := svc.CreateRun(ctx, userID, simID)
			if err != nil {
				t.Fatalf("second CreateRun: %v", err)
			}
			if _, err := svc.CompleteRun(ctx, userID, open.ID); err == nil || !strings.Contains(err.Error(), "terminal") {
				t.Fatalf("early complete err = %v", err)
			}
			// Starting again abandons the previous in-progress run.
			rerun, err := svc.CreateRun(ctx, userID, simID)
			if err != nil {
				t.Fatalf("rerun CreateRun: %v", err)
			}
			prev, err := svc.GetRun(ctx, userID, open.ID)
			if err != nil || prev.Status != domain.RunAbandoned {
				t.Fatalf("previous run = %+v err=%v", prev, err)
			}
			run = rerun
			if _, err := svc.SubmitStep(ctx, userID, run.ID, "a1", "b"); err != nil {
				t.Fatalf("rerun step1: %v", err)
			}
			if _, err := svc.SubmitStep(ctx, userID, run.ID, "a2", "y"); err != nil {
				t.Fatalf("rerun step2: %v", err)
			}
		}
		if _, err := svc.SubmitReflection(ctx, userID, run.ID, domain.Reflection{
			RunID: run.ID, Enjoyed: 5, Stress: 2, RepeatIt: i%2 == 0,
		}); err != nil {
			t.Fatalf("SubmitReflection %d: %v", i, err)
		}
		fit, err := svc.CareerFit(ctx, userID)
		if err != nil {
			t.Fatalf("CareerFit %d: %v", i, err)
		}
		if i < domain.MinimumCareerFitRuns-1 {
			if fit.Ready {
				t.Fatalf("fit ready too early at %d: %+v", i, fit)
			}
		} else if !fit.Ready || fit.BasedOnRuns < domain.MinimumCareerFitRuns || len(fit.Tracks) == 0 {
			t.Fatalf("final fit = %+v", fit)
		}
	}

	var events int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM platform.outbox WHERE type IN ('simulation.run.completed','career_fit.updated')`).Scan(&events); err != nil {
		t.Fatalf("count events: %v", err)
	}
	if events == 0 {
		t.Fatal("expected sim outbox events")
	}
	reportStored, ok, err := store.GetCareerFit(ctx, nil, userID)
	if err != nil || !ok || !reportStored.Ready {
		t.Fatalf("stored report = %+v ok=%v err=%v", reportStored, ok, err)
	}
}
