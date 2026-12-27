// Package app is the mentoring use cases.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/mentoring/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/idempotency"
)

// Repository is the mentoring persistence port.
type Repository interface {
	GetAvailability(ctx context.Context, mentorID uuid.UUID, from, to time.Time) ([]domain.Slot, error)
	GetRulesAndOffs(ctx context.Context, mentorID uuid.UUID) ([]domain.AvailabilityRule, []domain.TimeOff, error)
	PutAvailability(ctx context.Context, mentorID uuid.UUID, rules []domain.AvailabilityRule, offs []domain.TimeOff) error
	CreateBooking(ctx context.Context, tx db.Tx, mentorID, studentID uuid.UUID, start, end time.Time, kind string, topic *string, intake []byte) (uuid.UUID, error)
	GetBooking(ctx context.Context, id uuid.UUID) (domain.Booking, error)
	ListBookingsForUser(ctx context.Context, userID uuid.UUID, state string, cursorTime time.Time, cursorID uuid.UUID, cursorSet bool, limit int) ([]domain.Booking, error)
	UpdateBookingState(ctx context.Context, id uuid.UUID, from, to domain.BookingState, cancelledBy *uuid.UUID) (bool, error)
	UpdateBookingStateTx(ctx context.Context, tx db.Tx, id uuid.UUID, from, to domain.BookingState, cancelledBy *uuid.UUID) (bool, error)
	FlipExpiredHolds(ctx context.Context, tx db.Tx) error
	CountMentorBookingsInWeek(ctx context.Context, tx db.Tx, mentorID uuid.UUID, weekStart, weekEnd time.Time) (int, error)
	LockMentor(ctx context.Context, tx db.Tx, mentorID uuid.UUID) error
	SetMeetingURL(ctx context.Context, id uuid.UUID, url string) error
	SetMeetingURLTx(ctx context.Context, tx db.Tx, id uuid.UUID, url string) error
	SweepNoShow(ctx context.Context, cutoff time.Time) error
	SetBookingBrief(ctx context.Context, id uuid.UUID, brief []byte) error
	GetBookingBrief(ctx context.Context, id uuid.UUID) ([]byte, error)
	LastSessionSummary(ctx context.Context, mentorID, studentID, excludeID uuid.UUID) (*domain.BriefLastSession, error)
	ListActionItemsForUser(ctx context.Context, userID uuid.UUID, state string, limit int) ([]domain.ActionItem, error)
	GetSessionNotes(ctx context.Context, bookingID uuid.UUID) (domain.SessionNotes, error)
	UpsertSessionNotes(ctx context.Context, bookingID uuid.UUID, mentorSummary, studentNotes *string, expectedVersion int) (int, error)
	ListActionItems(ctx context.Context, bookingID uuid.UUID) ([]domain.ActionItem, error)
	CreateActionItem(ctx context.Context, bookingID, studentID, mentorID uuid.UUID, title string, dueAt *time.Time, topicID *uuid.UUID) (uuid.UUID, error)
	CreateActionItemTx(ctx context.Context, tx db.Tx, bookingID, studentID, mentorID uuid.UUID, title string, dueAt *time.Time, topicID *uuid.UUID) (uuid.UUID, error)
	UpdateActionItem(ctx context.Context, id, callerID uuid.UUID, state domain.ActionItemState) (bool, error)
	GetActionItem(ctx context.Context, id uuid.UUID) (domain.ActionItem, error)
	ListFeedback(ctx context.Context, bookingID uuid.UUID) ([]domain.Feedback, error)
	CreateFeedback(ctx context.Context, bookingID, authorID uuid.UUID, rating int, wouldRebook *bool, comment *string) error
}

// MentorDirectory resolves mentor profile facts cross-module.
type MentorDirectory interface {
	MentorProfile(ctx context.Context, mentorID uuid.UUID) (status string, weeklyCap int, err error)
}

// MeetingProvider creates a meeting link for a booking.
type MeetingProvider interface {
	CreateMeeting(ctx context.Context, bookingID uuid.UUID) (string, error)
}

// AuditEntry is one audited booking lifecycle action.
type AuditEntry struct {
	ActorID    uuid.UUID
	Action     string
	TargetType string
	TargetID   uuid.UUID
	Meta       map[string]any
}

// Auditor records audited actions inside the caller's transaction.
type Auditor interface {
	Record(ctx context.Context, tx db.Tx, e AuditEntry) error
}

// MentorDiscovery searches mentors (stub until M12).
type MentorDiscovery interface {
	Search(ctx context.Context, query string, limit int) ([]domain.MentorCard, error)
}

// LearningBriefPort supplies learning facts for the pre-session brief.
type LearningBriefPort interface {
	Progress(ctx context.Context, userID uuid.UUID) ([]domain.BriefProgressItem, []domain.BriefTopicNote, error)
	LatestGap(ctx context.Context, userID uuid.UUID) (*domain.BriefGap, error)
}

// SimBriefPort supplies simulation facts for the pre-session brief.
type SimBriefPort interface {
	RecentSimulation(ctx context.Context, userID uuid.UUID) (*domain.BriefSimulation, error)
}

// CatalogBriefPort resolves titles used in the pre-session brief.
type CatalogBriefPort interface {
	RoadmapTitle(ctx context.Context, roadmapID uuid.UUID) (string, error)
	RoleTitle(ctx context.Context, roleID uuid.UUID) (string, error)
}

// BriefSources groups the cross-module ports that build the brief.
type BriefSources struct {
	Learning LearningBriefPort
	Sim      SimBriefPort
	Catalog  CatalogBriefPort
}

// Service implements the mentoring use cases.
type Service struct {
	repo      Repository
	mentors   MentorDirectory
	meetings  MeetingProvider
	discovery MentorDiscovery
	events    EventAppender
	audit     Auditor
	idem      idempotency.Completer
	lifecycle LifecycleStore
	brief     BriefSources
	tx        db.TxRunner
	cache     map[cacheKey]cacheEntry
	mu        sync.Mutex
}

type cacheKey struct {
	mentor uuid.UUID
	from   int64
	to     int64
}

type cacheEntry struct {
	slots []domain.Slot
	until time.Time
}

// NewService creates a Service.
func NewService(repo Repository, mentors MentorDirectory, meetings MeetingProvider, discovery MentorDiscovery, tx db.TxRunner) *Service {
	return &Service{repo: repo, mentors: mentors, meetings: meetings, discovery: discovery, tx: tx, audit: noopAuditor{}, cache: make(map[cacheKey]cacheEntry)}
}

// SetBriefSources wires the cross-module ports used to build the brief.
func (s *Service) SetBriefSources(src BriefSources) { s.brief = src }

// SetIdempotency wires the transactional idempotency completer so critical
// booking writes commit their replay key in the same DB transaction (D-18).
func (s *Service) SetIdempotency(c idempotency.Completer) { s.idem = c }

// SetLifecycleStore wires the store used for rescheduling, completion objections,
// and private mentor rating replies.
func (s *Service) SetLifecycleStore(store LifecycleStore) { s.lifecycle = store }

// LifecycleStore returns the configured lifecycle store, if any.
func (s *Service) LifecycleStore() LifecycleStore { return s.lifecycle }

// SetEvents wires the outbox appender used for booking notifications.
func (s *Service) SetEvents(e EventAppender) { s.events = e }

// SetAudit wires the audit appender used for booking lifecycle records.
func (s *Service) SetAudit(a Auditor) {
	if a != nil {
		s.audit = a
	}
}

type noopAuditor struct{}

func (noopAuditor) Record(context.Context, db.Tx, AuditEntry) error { return nil }

func (s *Service) auditRecord(ctx context.Context, tx db.Tx, e AuditEntry) error {
	if s.audit == nil {
		return nil
	}
	return s.audit.Record(ctx, tx, e)
}

func (s *Service) appendEvent(ctx context.Context, tx db.Tx, e Event) error {
	if s.events == nil {
		return nil
	}
	return s.events.Append(ctx, tx, e)
}

// GetAvailability returns free slots for a mentor.
func (s *Service) GetAvailability(ctx context.Context, mentorID uuid.UUID, from, to time.Time) ([]domain.Slot, error) {
	if from.After(to) {
		return nil, domain.ErrInvalidAvailability
	}
	if to.Sub(from) > 60*24*time.Hour {
		to = from.Add(60 * 24 * time.Hour)
	}
	key := cacheKey{mentor: mentorID, from: from.UTC().Unix(), to: to.UTC().Unix()}
	s.mu.Lock()
	if e, ok := s.cache[key]; ok && time.Now().Before(e.until) {
		s.mu.Unlock()
		return e.slots, nil
	}
	s.mu.Unlock()
	slots, err := s.repo.GetAvailability(ctx, mentorID, from.UTC(), to.UTC())
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.cache[key] = cacheEntry{slots: slots, until: time.Now().Add(30 * time.Second)}
	s.mu.Unlock()
	return slots, nil
}

// PutAvailability replaces a mentor's rules and time off.
func (s *Service) PutAvailability(ctx context.Context, mentorID uuid.UUID, rules []domain.AvailabilityRule, offs []domain.TimeOff) error {
	if err := domain.ValidateAvailability(rules, offs); err != nil {
		return err
	}
	if err := s.repo.PutAvailability(ctx, mentorID, rules, offs); err != nil {
		return err
	}
	s.mu.Lock()
	for k := range s.cache {
		if k.mentor == mentorID {
			delete(s.cache, k)
		}
	}
	s.mu.Unlock()
	return nil
}

// CreateBooking creates a confirmed booking.
func (s *Service) CreateBooking(ctx context.Context, studentID uuid.UUID, mentorID uuid.UUID, start time.Time, minutes int, kind string, topic *string, intake []byte) (domain.Booking, error) {
	if studentID == mentorID {
		return domain.Booking{}, domain.ErrSelfBooking
	}
	if minutes != 30 && minutes != 45 && minutes != 60 {
		return domain.Booking{}, domain.ErrInvalidAvailability
	}
	if kind == "" {
		kind = "qna"
	}
	if !validKind(kind) {
		return domain.Booking{}, domain.ErrInvalidAvailability
	}
	now := time.Now().UTC()
	if start.Before(now.Add(2 * time.Hour)) {
		return domain.Booking{}, domain.ErrInvalidAvailability
	}
	if start.After(now.Add(60 * 24 * time.Hour)) {
		return domain.Booking{}, domain.ErrInvalidAvailability
	}
	end := start.Add(time.Duration(minutes) * time.Minute)

	// mentor approved + cap
	if s.mentors == nil {
		return domain.Booking{}, apperr.Wrap(apperr.KindUnavailable, "mentor_directory_unavailable", "Mentor directory is not configured.", nil)
	}
	capN := 5
	st, c, err := s.mentors.MentorProfile(ctx, mentorID)
	if err != nil {
		return domain.Booking{}, err
	}
	if st != "approved" {
		return domain.Booking{}, domain.ErrNotApprovedMentor
	}
	if c > 0 {
		capN = c
	}

	// fits availability
	rules, offs, err := s.repo.GetRulesAndOffs(ctx, mentorID)
	if err != nil {
		return domain.Booking{}, err
	}
	if !domain.FitsAvailability(rules, offs, start, end) {
		return domain.Booking{}, domain.ErrInvalidAvailability
	}

	// compute ISO week bounds in UTC
	weekStart := start.UTC().Truncate(24 * time.Hour)
	for weekStart.Weekday() != time.Monday {
		weekStart = weekStart.AddDate(0, 0, -1)
	}
	weekEnd := weekStart.AddDate(0, 0, 7)

	var newID uuid.UUID
	err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if err := s.repo.FlipExpiredHolds(ctx, tx); err != nil {
			return err
		}
		if err := s.repo.LockMentor(ctx, tx, mentorID); err != nil {
			return err
		}
		n, err := s.repo.CountMentorBookingsInWeek(ctx, tx, mentorID, weekStart, weekEnd)
		if err != nil {
			return err
		}
		if n >= capN {
			return domain.ErrMentorCapacity
		}
		id, err := s.repo.CreateBooking(ctx, tx, mentorID, studentID, start, end, kind, topic, intake)
		if err != nil {
			return err
		}
		newID = id
		return nil
	})
	if err != nil {
		if errors.Is(err, domain.ErrSlotTaken) {
			return domain.Booking{}, domain.ErrSlotTaken
		}
		if errors.Is(err, domain.ErrMentorCapacity) {
			return domain.Booking{}, domain.ErrMentorCapacity
		}
		return domain.Booking{}, err
	}
	b, err := s.repo.GetBooking(ctx, newID)
	if err != nil {
		return domain.Booking{}, err
	}
	if s.meetings == nil {
		_ = s.cancelUnlinkedBooking(ctx, newID)
		return domain.Booking{}, domain.ErrMeetingUnavailable
	}
	url, meetErr := s.meetings.CreateMeeting(ctx, newID)
	if meetErr != nil || domain.ValidateMeetingURL(url) != nil {
		_ = s.cancelUnlinkedBooking(ctx, newID)
		return domain.Booking{}, domain.ErrMeetingUnavailable
	}
	// Store the link, append the notification event and record the audit row
	// together. The notify consumer dedupes on bookingId, so a retry cannot
	// create a second inbox row.
	if err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if err := s.repo.SetMeetingURLTx(ctx, tx, newID, url); err != nil {
			return err
		}
		b.MeetingURL = &url
		if s.events != nil {
			eb := b
			if err := s.appendEvent(ctx, tx, newBookingEvent(EventBookingConfirmed, eb, time.Now().UTC(), nil)); err != nil {
				return err
			}
		}
		if err := s.auditRecord(ctx, tx, AuditEntry{
			ActorID:    studentID,
			Action:     "mentoring.booking.confirm",
			TargetType: "booking",
			TargetID:   newID,
			Meta: map[string]any{
				"mentorId":  mentorID.String(),
				"studentId": studentID.String(),
				"start":     start.UTC().Format(time.RFC3339),
				"end":       end.UTC().Format(time.RFC3339),
				"kind":      kind,
			},
		}); err != nil {
			return err
		}
		return idempotency.CompleteInTx(ctx, tx, s.idem, 201, b)
	}); err != nil {
		_ = s.cancelUnlinkedBooking(ctx, newID)
		return domain.Booking{}, err
	}
	if br, berr := s.buildBrief(ctx, b); berr == nil {
		if raw, merr := json.Marshal(br); merr == nil {
			_ = s.repo.SetBookingBrief(ctx, newID, raw)
		}
	}
	return b, nil
}

// cancelUnlinkedBooking withdraws a booking that has no valid meeting link.
func (s *Service) cancelUnlinkedBooking(ctx context.Context, id uuid.UUID) error {
	return s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		ok, err := s.repo.UpdateBookingStateTx(ctx, tx, id, domain.BookingConfirmed, domain.BookingCancelled, nil)
		if err != nil || !ok {
			return err
		}
		return s.auditRecord(ctx, tx, AuditEntry{
			Action:     "mentoring.booking.cancel",
			TargetType: "booking",
			TargetID:   id,
			Meta:       map[string]any{"reason": "meeting_unavailable"},
		})
	})
}

// SweepNoShow marks confirmed bookings past cutoff as no-show.
func (s *Service) SweepNoShow(ctx context.Context, cutoff time.Time) error {
	return s.repo.SweepNoShow(ctx, cutoff)
}

// FlipExpiredHolds marks expired holds.
func (s *Service) FlipExpiredHolds(ctx context.Context) error {
	return s.repo.FlipExpiredHolds(ctx, nil)
}

const (
	briefProgressLimit = 10
	briefNotesLimit    = 3
	briefActionLimit   = 5
)

// GetBrief returns the stored pre-session brief for the mentor, building and
// storing it on first read when a booking has none yet.
func (s *Service) GetBrief(ctx context.Context, callerID, bookingID uuid.UUID, isAdmin bool) (domain.Brief, error) {
	b, err := s.repo.GetBooking(ctx, bookingID)
	if err != nil {
		return domain.Brief{}, err
	}
	if !isAdmin && b.MentorID != callerID {
		return domain.Brief{}, domain.ErrNotParticipant
	}
	raw, err := s.repo.GetBookingBrief(ctx, bookingID)
	if err != nil {
		return domain.Brief{}, err
	}
	if len(raw) > 0 {
		var br domain.Brief
		if err := json.Unmarshal(raw, &br); err == nil {
			br.BookingID = b.ID
			return br, nil
		}
	}
	br, err := s.buildBrief(ctx, b)
	if err != nil {
		return domain.Brief{}, err
	}
	if raw, merr := json.Marshal(br); merr == nil {
		_ = s.repo.SetBookingBrief(ctx, bookingID, raw)
	}
	return br, nil
}

// buildBrief assembles the mentor's pre-session brief from the booking and the
// other modules' ports. A failing optional source leaves its section empty.
func (s *Service) buildBrief(ctx context.Context, b domain.Booking) (domain.Brief, error) {
	out := domain.Brief{
		BookingID:   b.ID,
		GeneratedAt: time.Now().UTC(),
	}
	if b.Topic != nil {
		out.Goal = strings.TrimSpace(*b.Topic)
	}
	if len(b.Intake) > 0 && string(b.Intake) != "null" {
		out.Intake = json.RawMessage(append([]byte(nil), b.Intake...))
		var m map[string]any
		if json.Unmarshal(b.Intake, &m) == nil {
			if g, ok := m["goal"].(string); ok && strings.TrimSpace(g) != "" {
				out.Goal = strings.TrimSpace(g)
			}
		}
	}

	items, err := s.repo.ListActionItemsForUser(ctx, b.StudentID, "open", briefActionLimit)
	if err != nil {
		return domain.Brief{}, err
	}
	for _, it := range items {
		out.OpenActionItems = append(out.OpenActionItems, domain.BriefActionItem{
			ID:        it.ID,
			BookingID: it.BookingID,
			Title:     it.Title,
			State:     it.State,
			DueAt:     it.DueAt,
			CreatedAt: it.CreatedAt,
		})
	}

	last, err := s.repo.LastSessionSummary(ctx, b.MentorID, b.StudentID, b.ID)
	if err != nil {
		return domain.Brief{}, err
	}
	out.LastSession = last

	if s.brief.Learning != nil {
		if progress, notes, err := s.brief.Learning.Progress(ctx, b.StudentID); err == nil {
			sort.SliceStable(progress, func(i, j int) bool {
				return progress[i].UpdatedAt.After(progress[j].UpdatedAt)
			})
			if len(progress) > briefProgressLimit {
				progress = progress[:briefProgressLimit]
			}
			out.RoadmapProgress = progress
			sort.SliceStable(notes, func(i, j int) bool {
				return notes[i].UpdatedAt.After(notes[j].UpdatedAt)
			})
			if len(notes) > briefNotesLimit {
				notes = notes[:briefNotesLimit]
			}
			out.TopicNotes = notes
		}
		if gap, err := s.brief.Learning.LatestGap(ctx, b.StudentID); err == nil {
			out.LatestGap = gap
		}
	}

	if s.brief.Sim != nil {
		if sim, err := s.brief.Sim.RecentSimulation(ctx, b.StudentID); err == nil {
			out.RecentSimulation = sim
		}
	}

	if s.brief.Catalog != nil {
		titles := map[uuid.UUID]string{}
		title := func(id uuid.UUID) string {
			if t, ok := titles[id]; ok {
				return t
			}
			t, err := s.brief.Catalog.RoadmapTitle(ctx, id)
			if err != nil {
				t = ""
			}
			titles[id] = t
			return t
		}
		for i := range out.RoadmapProgress {
			out.RoadmapProgress[i].RoadmapTitle = title(out.RoadmapProgress[i].RoadmapID)
		}
		for i := range out.TopicNotes {
			out.TopicNotes[i].RoadmapTitle = title(out.TopicNotes[i].RoadmapID)
		}
		if out.LatestGap != nil {
			if t, err := s.brief.Catalog.RoleTitle(ctx, out.LatestGap.RoleID); err == nil {
				out.LatestGap.RoleTitle = t
			}
		}
	}
	return out, nil
}

// DiscoverMentors searches mentors.
func (s *Service) DiscoverMentors(ctx context.Context, query string, limit int) ([]domain.MentorCard, error) {
	if s.discovery == nil {
		return []domain.MentorCard{}, nil
	}
	return s.discovery.Search(ctx, query, limit)
}

// UpcomingBookings returns the caller's upcoming confirmed/held bookings.
func (s *Service) UpcomingBookings(ctx context.Context, userID uuid.UUID, limit int) ([]domain.Booking, error) {
	if limit <= 0 {
		limit = 5
	}
	now := time.Now().UTC()
	out := []domain.Booking{}
	for _, st := range []string{"confirmed", "held"} {
		bs, err := s.repo.ListBookingsForUser(ctx, userID, st, time.Time{}, uuid.Nil, false, limit)
		if err != nil {
			return nil, err
		}
		for _, b := range bs {
			if b.Start.After(now) {
				out = append(out, b)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Start.Before(out[j].Start) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func validKind(kind string) bool {
	switch kind {
	case "roadmap_review", "cv_review", "project_review", "mock_interview", "academic_help", "qna":
		return true
	}
	return false
}

// OpenActionItems returns open action items for the user.
func (s *Service) OpenActionItems(ctx context.Context, userID uuid.UUID, limit int) ([]domain.ActionItem, error) {
	return s.repo.ListActionItemsForUser(ctx, userID, "open", limit)
}

// CancelBooking cancels a booking if the caller is a participant and state allows.
func (s *Service) CancelBooking(ctx context.Context, callerID, bookingID uuid.UUID) (domain.Booking, error) {
	b, err := s.repo.GetBooking(ctx, bookingID)
	if err != nil {
		return domain.Booking{}, err
	}
	if b.StudentID != callerID && b.MentorID != callerID {
		return domain.Booking{}, domain.ErrNotParticipant
	}
	if !domain.CanTransition(b.State, domain.BookingCancelled) {
		return domain.Booking{}, domain.ErrInvalidTransition
	}
	// Update booking state inside tx and record late cancellation metadata (D-20).
	now := time.Now().UTC()
	late := domain.IsLateCancellation(b.Start, now)
	cb := callerID
	err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		ok, err := s.repo.UpdateBookingStateTx(ctx, tx, bookingID, b.State, domain.BookingCancelled, &cb)
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrInvalidTransition
		}
		b.State = domain.BookingCancelled
		b.Version++
		b.CancelledBy = &cb
		if err := s.appendEvent(ctx, tx, newBookingEvent(EventBookingCancelled, b, now, &cb)); err != nil {
			return err
		}
		if err := s.auditRecord(ctx, tx, AuditEntry{
			ActorID:    callerID,
			Action:     "mentoring.booking.cancel",
			TargetType: "booking",
			TargetID:   bookingID,
			Meta: map[string]any{
				"mentorId":         b.MentorID.String(),
				"studentId":        b.StudentID.String(),
				"lateCancellation": late,
			},
		}); err != nil {
			return err
		}
		return idempotency.CompleteInTx(ctx, tx, s.idem, 200, b)
	})
	if err != nil {
		return domain.Booking{}, err
	}
	return s.repo.GetBooking(ctx, bookingID)
}

// CompleteBooking allows either participant (student or mentor) to confirm
// completion after the scheduled start (D-26).
func (s *Service) CompleteBooking(ctx context.Context, callerID, bookingID uuid.UUID) (domain.Booking, error) {
	b, err := s.repo.GetBooking(ctx, bookingID)
	if err != nil {
		return domain.Booking{}, err
	}
	if b.MentorID != callerID && b.StudentID != callerID {
		return domain.Booking{}, domain.ErrNotParticipant
	}
	now := time.Now().UTC()
	if now.Before(b.Start) {
		return domain.Booking{}, domain.ErrSessionNotStarted
	}
	if !domain.CanTransition(b.State, domain.BookingCompleted) {
		return domain.Booking{}, domain.ErrInvalidTransition
	}
	err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		ok, err := s.repo.UpdateBookingStateTx(ctx, tx, bookingID, b.State, domain.BookingCompleted, nil)
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrInvalidTransition
		}
		b.State = domain.BookingCompleted
		b.Version++
		if err := s.appendEvent(ctx, tx, newBookingLifecycleEvent(EventBookingCompleted, b, now)); err != nil {
			return err
		}
		return s.auditRecord(ctx, tx, AuditEntry{
			ActorID:    callerID,
			Action:     "mentoring.booking.complete",
			TargetType: "booking",
			TargetID:   bookingID,
			Meta: map[string]any{
				"mentorId":        b.MentorID.String(),
				"studentId":       b.StudentID.String(),
				"confirmedBy":     callerID.String(),
				"objectionWindow": domain.CompletionObjectionWindow.String(),
			},
		})
	})
	if err != nil {
		return domain.Booking{}, err
	}
	return s.repo.GetBooking(ctx, bookingID)
}

// NoShowBooking allows either present participant to report the other party as
// absent within the 24-hour reporting window after session start (D-25, D-47).
func (s *Service) NoShowBooking(ctx context.Context, callerID, bookingID uuid.UUID) (domain.Booking, error) {
	b, err := s.repo.GetBooking(ctx, bookingID)
	if err != nil {
		return domain.Booking{}, err
	}
	if b.MentorID != callerID && b.StudentID != callerID {
		return domain.Booking{}, domain.ErrNotParticipant
	}
	now := time.Now().UTC()
	if err := domain.CanReportNoShow(b.Start, now); err != nil {
		return domain.Booking{}, err
	}
	if !domain.CanTransition(b.State, domain.BookingNoShow) {
		return domain.Booking{}, domain.ErrInvalidTransition
	}
	err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		ok, err := s.repo.UpdateBookingStateTx(ctx, tx, bookingID, b.State, domain.BookingNoShow, nil)
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrInvalidTransition
		}
		b.State = domain.BookingNoShow
		b.Version++
		if err := s.appendEvent(ctx, tx, newBookingLifecycleEvent(EventBookingNoShow, b, now)); err != nil {
			return err
		}
		return s.auditRecord(ctx, tx, AuditEntry{
			ActorID:    callerID,
			Action:     "mentoring.booking.no_show",
			TargetType: "booking",
			TargetID:   bookingID,
			Meta: map[string]any{
				"mentorId":   b.MentorID.String(),
				"studentId":  b.StudentID.String(),
				"reportedBy": callerID.String(),
			},
		})
	})
	if err != nil {
		return domain.Booking{}, err
	}
	return s.repo.GetBooking(ctx, bookingID)
}

// UpdateMeetingLink lets the mentor replace the generated meeting link with an
// external one (for example a Google Meet link). The URL must be public HTTPS.
func (s *Service) UpdateMeetingLink(ctx context.Context, callerID, bookingID uuid.UUID, rawURL string) (domain.Booking, error) {
	if err := domain.ValidateMeetingURL(rawURL); err != nil {
		return domain.Booking{}, apperr.Wrap(apperr.KindValidation, "invalid_meeting_url", "Enter a valid public HTTPS meeting link.", err)
	}
	b, err := s.repo.GetBooking(ctx, bookingID)
	if err != nil {
		return domain.Booking{}, err
	}
	if b.MentorID != callerID {
		return domain.Booking{}, domain.ErrNotParticipant
	}
	if domain.IsTerminal(b.State) {
		return domain.Booking{}, domain.ErrInvalidTransition
	}
	url := strings.TrimSpace(rawURL)
	if err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if err := s.repo.SetMeetingURLTx(ctx, tx, bookingID, url); err != nil {
			return err
		}
		return s.auditRecord(ctx, tx, AuditEntry{
			ActorID:    callerID,
			Action:     "mentoring.booking.meeting_link.update",
			TargetType: "booking",
			TargetID:   bookingID,
			Meta: map[string]any{
				"mentorId":  b.MentorID.String(),
				"studentId": b.StudentID.String(),
			},
		})
	}); err != nil {
		return domain.Booking{}, err
	}
	b.MeetingURL = &url
	return b, nil
}

// GetBooking returns a booking if caller participates.
func (s *Service) GetBooking(ctx context.Context, callerID uuid.UUID, bookingID uuid.UUID, isAdmin bool) (domain.Booking, error) {
	b, err := s.repo.GetBooking(ctx, bookingID)
	if err != nil {
		return domain.Booking{}, err
	}
	if !isAdmin && b.StudentID != callerID && b.MentorID != callerID {
		return domain.Booking{}, domain.ErrNotParticipant
	}
	return b, nil
}

// ListBookings returns bookings for the caller.
func (s *Service) ListBookings(ctx context.Context, userID uuid.UUID, state string, cursorTime time.Time, cursorID uuid.UUID, cursorSet bool, limit int) ([]domain.Booking, *uuid.UUID, *time.Time, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	items, err := s.repo.ListBookingsForUser(ctx, userID, state, cursorTime, cursorID, cursorSet, limit+1)
	if err != nil {
		return nil, nil, nil, err
	}
	var nextCursorTime *time.Time
	var nextCursorID *uuid.UUID
	if len(items) > limit {
		items = items[:limit]
		last := items[len(items)-1]
		t := last.CreatedAt
		id := last.ID
		nextCursorTime = &t
		nextCursorID = &id
	}
	return items, nextCursorID, nextCursorTime, nil
}

// GetSessionNotes returns notes if caller participates.
func (s *Service) GetSessionNotes(ctx context.Context, callerID, bookingID uuid.UUID) (domain.SessionNotes, error) {
	b, err := s.repo.GetBooking(ctx, bookingID)
	if err != nil {
		return domain.SessionNotes{}, err
	}
	if b.StudentID != callerID && b.MentorID != callerID {
		return domain.SessionNotes{}, domain.ErrNotParticipant
	}
	return s.repo.GetSessionNotes(ctx, bookingID)
}

// PutSessionNotes updates notes with optimistic concurrency (expectedVersion 0 = create).
func (s *Service) PutSessionNotes(ctx context.Context, callerID, bookingID uuid.UUID, mentorSummary, studentNotes *string, expectedVersion int) (int, error) {
	b, err := s.repo.GetBooking(ctx, bookingID)
	if err != nil {
		return 0, err
	}
	if b.StudentID != callerID && b.MentorID != callerID {
		return 0, domain.ErrNotParticipant
	}
	// Each participant writes only their own field.
	if b.MentorID == callerID && b.StudentID != callerID {
		studentNotes = nil
	}
	if b.StudentID == callerID && b.MentorID != callerID {
		mentorSummary = nil
	}
	return s.repo.UpsertSessionNotes(ctx, bookingID, mentorSummary, studentNotes, expectedVersion)
}

// ListActionItems returns action items if caller participates.
func (s *Service) ListActionItems(ctx context.Context, callerID, bookingID uuid.UUID) ([]domain.ActionItem, error) {
	b, err := s.repo.GetBooking(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	if b.StudentID != callerID && b.MentorID != callerID {
		return nil, domain.ErrNotParticipant
	}
	return s.repo.ListActionItems(ctx, bookingID)
}

// CreateActionItem creates an action item (mentor only).
func (s *Service) CreateActionItem(ctx context.Context, callerID, bookingID uuid.UUID, title string, dueAt *time.Time, topicID *uuid.UUID) (domain.ActionItem, error) {
	b, err := s.repo.GetBooking(ctx, bookingID)
	if err != nil {
		return domain.ActionItem{}, err
	}
	if b.MentorID != callerID {
		return domain.ActionItem{}, domain.ErrNotParticipant
	}
	title, err = domain.NormalizeActionItemTitle(title)
	if err != nil {
		return domain.ActionItem{}, err
	}
	var id uuid.UUID
	err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		createdID, err := s.repo.CreateActionItemTx(ctx, tx, bookingID, b.StudentID, b.MentorID, title, dueAt, topicID)
		if err != nil {
			return err
		}
		id = createdID
		return s.appendEvent(ctx, tx, newActionItemCreatedEvent(id, bookingID, b.StudentID, topicID, time.Now().UTC()))
	})
	if err != nil {
		return domain.ActionItem{}, err
	}
	ai, err := s.repo.GetActionItem(ctx, id)
	if err != nil {
		return domain.ActionItem{}, err
	}
	return ai, nil
}

// UpdateActionItem updates state (participant) and emits action_item.completed
// atomically when transitioning to done (D-07).
func (s *Service) UpdateActionItem(ctx context.Context, callerID, id uuid.UUID, state domain.ActionItemState) (domain.ActionItem, error) {
	if !domain.ValidActionItemState(state) {
		return domain.ActionItem{}, domain.ErrActionItemStateInvalid
	}
	ai, err := s.repo.GetActionItem(ctx, id)
	if err != nil {
		return domain.ActionItem{}, err
	}
	if ai.StudentID != callerID && ai.MentorID != callerID {
		return domain.ActionItem{}, domain.ErrNotParticipant
	}
	wasDone := ai.State == domain.ActionItemDone
	if err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		ok, err := s.repo.UpdateActionItem(ctx, id, callerID, state)
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrNotParticipant
		}
		if state == domain.ActionItemDone && !wasDone {
			return s.appendEvent(ctx, tx, newActionItemCompletedEvent(ai.ID, ai.BookingID, ai.StudentID, ai.TopicID, time.Now().UTC()))
		}
		return nil
	}); err != nil {
		return domain.ActionItem{}, err
	}
	return s.repo.GetActionItem(ctx, id)
}

// ListFeedback returns feedback if caller participates.
func (s *Service) ListFeedback(ctx context.Context, callerID, bookingID uuid.UUID) ([]domain.Feedback, error) {
	b, err := s.repo.GetBooking(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	if b.StudentID != callerID && b.MentorID != callerID {
		return nil, domain.ErrNotParticipant
	}
	return s.repo.ListFeedback(ctx, bookingID)
}

// CreateFeedback submits a student-only immutable rating once after completion (D-24).
func (s *Service) CreateFeedback(ctx context.Context, callerID, bookingID uuid.UUID, rating int, wouldRebook *bool, comment *string) error {
	b, err := s.repo.GetBooking(ctx, bookingID)
	if err != nil {
		return err
	}
	if b.StudentID != callerID {
		return domain.ErrStudentOnlyRating
	}
	if b.State != domain.BookingCompleted {
		return domain.ErrBookingNotCompleted
	}
	if rating < 1 || rating > 5 {
		return domain.ErrRatingInvalid
	}
	return s.repo.CreateFeedback(ctx, bookingID, callerID, rating, wouldRebook, comment)
}

// MapError translates domain errors into app errors.
func MapError(err error) error {
	switch {
	case errors.Is(err, domain.ErrSlotTaken):
		return apperr.Wrap(apperr.KindConflict, "slot_taken", err.Error(), err)
	case errors.Is(err, domain.ErrInvalidAvailability):
		return apperr.Wrap(apperr.KindValidation, "invalid_request", err.Error(), err)
	case errors.Is(err, domain.ErrInvalidTransition):
		return apperr.Wrap(apperr.KindConflict, "invalid_state", err.Error(), err)
	case errors.Is(err, domain.ErrNotParticipant),
		errors.Is(err, domain.ErrStudentOnlyRating),
		errors.Is(err, domain.ErrMentorOnlyReply),
		errors.Is(err, domain.ErrSelfRescheduleDecision),
		errors.Is(err, domain.ErrSelfCompletionObjection):
		return apperr.Wrap(apperr.KindForbidden, "forbidden", err.Error(), err)
	case errors.Is(err, domain.ErrNoShowWindowClosed),
		errors.Is(err, domain.ErrSessionNotStarted),
		errors.Is(err, domain.ErrRescheduleNotPending),
		errors.Is(err, domain.ErrObjectionWindowClosed),
		errors.Is(err, domain.ErrReplyAlreadyExists):
		return apperr.Wrap(apperr.KindConflict, "invalid_state", err.Error(), err)
	case errors.Is(err, domain.ErrReplyBodyInvalid),
		errors.Is(err, domain.ErrObjectionReasonRequired):
		return apperr.Wrap(apperr.KindValidation, "invalid_request", err.Error(), err)
	case errors.Is(err, domain.ErrMentorCapacity):
		return apperr.Wrap(apperr.KindConflict, "capacity_reached", err.Error(), err)
	case errors.Is(err, domain.ErrNotApprovedMentor):
		return apperr.Wrap(apperr.KindForbidden, "mentor_not_approved", err.Error(), err)
	case errors.Is(err, domain.ErrSelfBooking):
		return apperr.Wrap(apperr.KindValidation, "invalid_request", err.Error(), err)
	case errors.Is(err, domain.ErrVersionConflict):
		return apperr.Wrap(apperr.KindPreconditionFailed, "version_conflict", err.Error(), err)
	case errors.Is(err, domain.ErrDuplicateFeedback):
		return apperr.Wrap(apperr.KindConflict, "duplicate_feedback", err.Error(), err)
	case errors.Is(err, domain.ErrMeetingUnavailable):
		return apperr.Wrap(apperr.KindUnavailable, "meeting_unavailable", err.Error(), err)
	case errors.Is(err, domain.ErrBookingNotCompleted):
		return apperr.Wrap(apperr.KindConflict, "invalid_state", err.Error(), err)
	case errors.Is(err, domain.ErrRatingInvalid),
		errors.Is(err, domain.ErrActionItemTitleInvalid),
		errors.Is(err, domain.ErrActionItemStateInvalid):
		return apperr.Wrap(apperr.KindValidation, "invalid_request", err.Error(), err)
	}
	return err
}
