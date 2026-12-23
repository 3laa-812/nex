// Package postgres is the mentoring persistence adapter.
package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	mentoringdb "github.com/3laa-812/nex/backend/internal/modules/mentoring/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/mentoring/domain"
)

// Store implements the mentoring persistence operations.
type Store struct {
	pool *pgxpool.Pool
	q    *mentoringdb.Queries
}

// NewStore creates a Store.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: mentoringdb.New(pool)}
}

// GetRulesAndOffs loads a mentor's availability rules and time off.
func (s *Store) GetRulesAndOffs(ctx context.Context, mentorID uuid.UUID) ([]domain.AvailabilityRule, []domain.TimeOff, error) {
	rules, err := s.q.ListAvailabilityRules(ctx, mentorID)
	if err != nil {
		return nil, nil, err
	}
	offs, err := s.q.ListTimeOff(ctx, mentorID)
	if err != nil {
		return nil, nil, err
	}
	dRules := make([]domain.AvailabilityRule, 0, len(rules))
	for _, r := range rules {
		dRules = append(dRules, domain.AvailabilityRule{
			ID:          r.ID,
			MentorID:    r.MentorID,
			Weekday:     int(r.Weekday),
			StartTime:   r.StartTime,
			EndTime:     r.EndTime,
			TZ:          r.Tz,
			SlotMinutes: int(r.SlotMinutes),
			Active:      r.Active,
		})
	}
	dOffs := make([]domain.TimeOff, 0, len(offs))
	for _, o := range offs {
		dOffs = append(dOffs, domain.TimeOff{
			ID:       o.ID,
			MentorID: o.MentorID,
			Start:    o.StartAt,
			End:      o.EndAt,
		})
	}
	return dRules, dOffs, nil
}

// GetAvailability computes free slots for a mentor inside [from, to].
func (s *Store) GetAvailability(ctx context.Context, mentorID uuid.UUID, from, to time.Time) ([]domain.Slot, error) {
	rules, err := s.q.ListAvailabilityRules(ctx, mentorID)
	if err != nil {
		return nil, err
	}
	offs, err := s.q.ListTimeOff(ctx, mentorID)
	if err != nil {
		return nil, err
	}
	bks, err := s.q.ListMentorBookingsInRange(ctx, mentoringdb.ListMentorBookingsInRangeParams{
		MentorID: mentorID,
		FromAt:   from.UTC(),
		ToAt:     to.UTC(),
	})
	if err != nil {
		return nil, err
	}

	dRules := make([]domain.AvailabilityRule, 0, len(rules))
	for _, r := range rules {
		dRules = append(dRules, domain.AvailabilityRule{
			ID:          r.ID,
			MentorID:    r.MentorID,
			Weekday:     int(r.Weekday),
			StartTime:   r.StartTime,
			EndTime:     r.EndTime,
			TZ:          r.Tz,
			SlotMinutes: int(r.SlotMinutes),
			Active:      r.Active,
		})
	}
	dOffs := make([]domain.TimeOff, 0, len(offs))
	for _, o := range offs {
		dOffs = append(dOffs, domain.TimeOff{
			ID:       o.ID,
			MentorID: o.MentorID,
			Start:    o.StartAt,
			End:      o.EndAt,
		})
	}
	dBks := make([]domain.BookingRange, 0, len(bks))
	for _, b := range bks {
		dBks = append(dBks, domain.BookingRange{Start: b.StartAt, End: b.EndAt})
	}

	slots := domain.Availability(dRules, dOffs, dBks, time.Now().UTC(), from, to)
	return slots, nil
}

// PutAvailability replaces a mentor's rules and time off.
func (s *Store) PutAvailability(ctx context.Context, mentorID uuid.UUID, rules []domain.AvailabilityRule, offs []domain.TimeOff) error {
	if err := s.q.ReplaceAvailabilityRules(ctx, mentorID); err != nil {
		return err
	}
	for _, r := range rules {
		id := r.ID
		if id == uuid.Nil {
			id = uuid.New()
		}
		st, err := stringToPgTime(r.StartTime)
		if err != nil {
			return err
		}
		en, err := stringToPgTime(r.EndTime)
		if err != nil {
			return err
		}
		if err := s.q.InsertAvailabilityRule(ctx, mentoringdb.InsertAvailabilityRuleParams{
			ID:          id,
			MentorID:    mentorID,
			Weekday:     int16(r.Weekday), //nolint:gosec
			StartTime:   st,
			EndTime:     en,
			Tz:          r.TZ,
			SlotMinutes: int16(r.SlotMinutes), //nolint:gosec
			Active:      r.Active,
		}); err != nil {
			return err
		}
	}
	if err := s.q.DeleteTimeOffByMentor(ctx, mentorID); err != nil {
		return err
	}
	for _, o := range offs {
		id := o.ID
		if id == uuid.Nil {
			id = uuid.New()
		}
		if _, err := s.q.InsertTimeOff(ctx, mentoringdb.InsertTimeOffParams{
			ID:       id,
			MentorID: mentorID,
			StartAt:  o.Start.UTC(),
			EndAt:    o.End.UTC(),
		}); err != nil {
			return err
		}
	}
	return nil
}

func stringToPgTime(s string) (pgtype.Time, error) {
	var t time.Time
	var err error
	for _, layout := range []string{"15:04:05", "15:04"} {
		t, err = time.Parse(layout, s)
		if err == nil {
			break
		}
	}
	if err != nil {
		return pgtype.Time{}, err
	}
	micros := int64((t.Hour()*3600 + t.Minute()*60 + t.Second()) * 1_000_000)
	return pgtype.Time{Microseconds: micros, Valid: true}, nil
}
