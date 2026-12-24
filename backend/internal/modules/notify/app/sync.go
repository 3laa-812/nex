package app

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/notify/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/httpx"
)

// SyncPage is one page of the per-user change feed.
type SyncPage struct {
	Cursor  int64
	Changes []domain.SyncChange
	HasMore bool
}

// SyncSince returns changes after since. A cursor whose remaining window is
// older than retention returns ErrSyncExpired (HTTP 410 sync_expired).
func (s *Service) SyncSince(ctx context.Context, userID uuid.UUID, since int64, limit int) (SyncPage, error) {
	if since < 0 {
		return SyncPage{}, apperr.BadRequest("since must not be negative")
	}
	limit = httpx.NormalizeLimit(limit)
	cutoff := s.now().UTC().Add(-s.cfg.Retention)
	var page SyncPage
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if since > 0 {
			expired, err := s.store.HasSyncOlderThan(ctx, tx, userID, since, cutoff)
			if err != nil {
				return err
			}
			if expired {
				return domain.ErrSyncExpired
			}
		}
		rows, err := s.store.ListSyncSince(ctx, tx, userID, since, limit+1)
		if err != nil {
			return err
		}
		hasMore := len(rows) > limit
		if hasMore {
			rows = rows[:limit]
		}
		cursor := since
		if len(rows) > 0 {
			cursor = rows[len(rows)-1].Seq
		} else {
			cur, err := s.store.GetCursor(ctx, tx, userID)
			if err != nil {
				return err
			}
			if cur > cursor {
				cursor = cur
			}
		}
		page = SyncPage{Cursor: cursor, Changes: rows, HasMore: hasMore}
		return nil
	})
	if err != nil {
		return SyncPage{}, Translate(err)
	}
	return page, nil
}

// Mutation is one offline write from the client queue.
type Mutation struct {
	MutationID   uuid.UUID
	Kind         string
	RoadmapID    uuid.UUID
	TopicID      uuid.UUID
	Status       string
	Note         string
	Body         string
	SubmissionID uuid.UUID
	EntryKind    string
	RunID        uuid.UUID
	StepKey      string
	OptionID     string
	BaseVersion  int
}

// MutationResult is the per-item outcome.
type MutationResult struct {
	MutationID uuid.UUID
	Status     string // applied, duplicate, failed
	Error      string
}

// ApplyMutations applies offline writes in order. Each mutation id is claimed
// before dispatch; a replay is reported duplicate and changes nothing.
func (s *Service) ApplyMutations(ctx context.Context, userID uuid.UUID, mutations []Mutation) ([]MutationResult, error) {
	if len(mutations) > 200 {
		return nil, apperr.BadRequest("at most 200 mutations per batch")
	}
	out := make([]MutationResult, 0, len(mutations))
	for _, m := range mutations {
		res := s.applyOne(ctx, userID, m)
		out = append(out, res)
	}
	return out, nil
}

func (s *Service) applyOne(ctx context.Context, userID uuid.UUID, m Mutation) MutationResult {
	res := MutationResult{MutationID: m.MutationID}
	if m.MutationID == uuid.Nil {
		res.Status = "failed"
		res.Error = "mutationId is required"
		return res
	}
	if !validMutation(m) {
		res.Status = "failed"
		res.Error = "mutation is invalid"
		return res
	}
	now := s.now().UTC()
	var claimed bool
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		ok, err := s.store.ClaimMutation(ctx, tx, userID, m.MutationID, m.Kind, now)
		if err != nil {
			return err
		}
		claimed = ok
		return nil
	})
	if err != nil {
		res.Status = "failed"
		res.Error = "could not record mutation"
		return res
	}
	if !claimed {
		res.Status = "duplicate"
		return res
	}
	if err := s.dispatchMutation(ctx, userID, m); err != nil {
		// Release the claim so a later retry can apply after the transient
		// condition clears. Rule violations stay failed in this response.
		_ = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
			return s.store.ReleaseMutation(ctx, tx, userID, m.MutationID)
		})
		res.Status = "failed"
		var ae *apperr.Error
		if errors.As(err, &ae) {
			res.Error = ae.Code
		} else {
			res.Error = "mutation failed"
		}
		return res
	}
	res.Status = "applied"
	return res
}

func validMutation(m Mutation) bool {
	switch m.Kind {
	case "topic_status":
		return m.RoadmapID != uuid.Nil && m.TopicID != uuid.Nil && m.Status != ""
	case "topic_note":
		return m.TopicID != uuid.Nil && (m.Body != "" || m.Note != "")
	case "process_log":
		return m.SubmissionID != uuid.Nil && m.Body != ""
	case "simulation_step":
		return m.RunID != uuid.Nil && m.StepKey != "" && m.OptionID != ""
	default:
		return false
	}
}

func (s *Service) dispatchMutation(ctx context.Context, userID uuid.UUID, m Mutation) error {
	switch m.Kind {
	case "topic_status":
		if s.learning == nil {
			return apperr.NotImplemented("learning sync is not configured")
		}
		return s.learning.ApplyTopicStatus(ctx, userID, m.RoadmapID, m.TopicID, m.Status, m.BaseVersion)
	case "topic_note":
		if s.learning == nil {
			return apperr.NotImplemented("learning sync is not configured")
		}
		body := m.Body
		if body == "" {
			body = m.Note
		}
		return s.learning.AppendTopicNote(ctx, userID, m.RoadmapID, m.TopicID, m.MutationID, body)
	case "process_log":
		if s.mission == nil {
			return apperr.NotImplemented("mission sync is not configured")
		}
		kind := m.EntryKind
		if kind == "" {
			kind = "note"
		}
		return s.mission.AppendProcessLog(ctx, userID, m.SubmissionID, m.MutationID, kind, m.Body)
	case "simulation_step":
		if s.sim == nil {
			return apperr.NotImplemented("simulation sync is not configured")
		}
		return s.sim.SubmitSimulationStep(ctx, userID, m.RunID, m.StepKey, m.OptionID)
	default:
		return apperr.BadRequest("unknown mutation kind")
	}
}
