package app

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/jackc/pgx/v5"

	"github.com/3laa-812/nex/backend/internal/modules/learning/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// MentoringPort is the real mentoring data source (replaces the fake dashboard port).
type MentoringPort interface {
	UpcomingBookings(ctx context.Context, userID uuid.UUID, limit int) ([]domain.MentoringSession, error)
	OpenActionItems(ctx context.Context, userID uuid.UUID, limit int) ([]domain.MentoringActionItem, error)
}

// Deps holds the learning dependencies.
type Deps struct {
	Tx        db.TxRunner
	Store     LearningStore
	Clock     Clock
	Roadmaps  RoadmapReader
	Roles     RoleReader
	Timezones TimezoneReader
	// RoleLister powers the learning.gap consumer. It is optional for the
	// read endpoints and required when that consumer is subscribed.
	RoleLister RoleLister
	// Mentoring powers the dashboard's mentoring section. Optional.
	Mentoring MentoringPort
	// Advisor sources. Optional; without them the advisor returns no matches.
	AdvisorRoadmaps AdvisorRoadmaps
	AdvisorProfile  AdvisorProfile
	AdvisorSignals  AdvisorSignals
}

// Service holds the learning use cases.
type Service struct {
	tx         db.TxRunner
	store      LearningStore
	clock      Clock
	roadmaps   RoadmapReader
	roles      RoleReader
	timezones  TimezoneReader
	roleLister RoleLister
	mentoring  MentoringPort
	advisor    AdvisorRoadmaps
	profile    AdvisorProfile
	signals    AdvisorSignals
}

// New returns a Service.
func New(deps Deps) *Service {
	return &Service{
		tx: deps.Tx, store: deps.Store, clock: deps.Clock, roadmaps: deps.Roadmaps,
		roles: deps.Roles, roleLister: deps.RoleLister, mentoring: deps.Mentoring,
		timezones: deps.Timezones,
		advisor:   deps.AdvisorRoadmaps, profile: deps.AdvisorProfile, signals: deps.AdvisorSignals,
	}
}

// userLocation resolves the student's IANA timezone, falling back to UTC.
func (s *Service) userLocation(ctx context.Context, userID uuid.UUID) *time.Location {
	if s.timezones != nil {
		if tz, err := s.timezones.Timezone(ctx, userID); err == nil && tz != "" {
			if loc, err := time.LoadLocation(tz); err == nil {
				return loc
			}
		}
	}
	return time.UTC
}

// localDay returns the calendar day of at in the student's timezone, expressed
// as a UTC midnight so the date column stores the local day.
func (s *Service) localDay(ctx context.Context, userID uuid.UUID, at time.Time) time.Time {
	loc := s.userLocation(ctx, userID)
	local := at.In(loc)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
}

// SetMentoring wires the real mentoring port after construction.
func (s *Service) SetMentoring(m MentoringPort) { s.mentoring = m }

// RecordRoomAttendance records the qualifying activity day for a member who
// attended at least ten minutes of a room session (M10-T4).
func (s *Service) RecordRoomAttendance(ctx context.Context, tx db.Tx, userID uuid.UUID, at time.Time) error {
	day := s.localDay(ctx, userID, at)
	return s.store.RecordActivity(ctx, tx, userID, day, 1)
}

// GetRoadmapProgress implements the use case.
func (s *Service) GetRoadmapProgress(ctx context.Context, userID, roadmapID uuid.UUID) ([]domain.TopicProgress, error) {
	var out []domain.TopicProgress
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		v, err := s.store.ListTopicProgressByRoadmap(ctx, tx, userID, roadmapID)
		if err != nil {
			return err
		}
		out = v
		return nil
	})
	if err != nil {
		return nil, Translate(err)
	}
	return out, nil
}

// UpdateTopicProgress implements the use case.
func (s *Service) UpdateTopicProgress(ctx context.Context, userID, roadmapID, topicID uuid.UUID, status domain.TopicStatus, note string, expectedVersion int) (domain.TopicProgress, error) {
	if !status.Valid() {
		return domain.TopicProgress{}, apperr.Wrap(apperr.KindValidation, "status_invalid", "unknown status", nil)
	}
	var out domain.TopicProgress
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		existing, err := s.store.GetTopicProgress(ctx, tx, userID, roadmapID, topicID)
		if err != nil {
			// not found -> insert
			p := domain.TopicProgress{
				UserID:    userID,
				RoadmapID: roadmapID,
				TopicID:   topicID,
				Status:    status,
				Note:      note,
				Version:   1,
				UpdatedAt: s.clock.Now(),
			}
			created, err := s.store.InsertTopicProgress(ctx, tx, p)
			if err != nil {
				return err
			}
			out = created
			// record activity if done
			if status == domain.TopicDone {
				if err := s.store.RecordActivity(ctx, tx, userID, s.localDay(ctx, userID, s.clock.Now()), 1); err != nil {
					return err
				}
			}
			return nil
		}
		// existing
		if expectedVersion < 1 || expectedVersion != existing.Version {
			return domain.ErrVersionConflict
		}
		updated, err := s.store.UpdateTopicProgress(ctx, tx, domain.TopicProgress{
			UserID:    userID,
			RoadmapID: roadmapID,
			TopicID:   topicID,
			Status:    status,
			Note:      note,
		}, expectedVersion)
		if err != nil {
			return err
		}
		out = updated
		if status == domain.TopicDone && existing.Status != domain.TopicDone {
			if err := s.store.RecordActivity(ctx, tx, userID, s.localDay(ctx, userID, s.clock.Now()), 1); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return domain.TopicProgress{}, Translate(err)
	}
	return out, nil
}

// GetActivity implements the use case.
func (s *Service) GetActivity(ctx context.Context, userID uuid.UUID, days int) ([]domain.ActivityDay, error) {
	if days <= 0 {
		days = 30
	}
	since := s.clock.Now().UTC().AddDate(0, 0, -days).Truncate(24 * time.Hour)
	var out []domain.ActivityDay
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		v, err := s.store.ListActivityDays(ctx, tx, userID, since)
		if err != nil {
			return err
		}
		out = v
		return nil
	})
	if err != nil {
		return nil, Translate(err)
	}
	return out, nil
}

// AdvisorRecommendations scores published roadmaps with the rules-based
// advisor. Request values take priority; missing profile and career-fit
// signals fill the gaps.
func (s *Service) AdvisorRecommendations(ctx context.Context, userID uuid.UUID, req domain.AdvisorRequest) ([]domain.AdvisorRecommendation, error) {
	if s.profile != nil {
		if interests, hours, goal, err := s.profile.AdvisorProfile(ctx, userID); err == nil {
			if len(req.TrackInterests) == 0 && req.TrackID == nil {
				req.TrackInterests = interests
			}
			if req.WeeklyHours == 0 {
				req.WeeklyHours = hours
			}
			if len(req.Goals) == 0 && strings.TrimSpace(goal) != "" {
				req.Goals = []string{goal}
			}
		}
	}
	if s.signals != nil {
		if top, enjoyment, err := s.signals.CareerFitSignals(ctx, userID); err == nil {
			if req.TopTrackID == nil {
				req.TopTrackID = top
			}
			if len(req.TrackEnjoyment) == 0 {
				req.TrackEnjoyment = enjoyment
			}
		}
	}
	if s.advisor == nil {
		return []domain.AdvisorRecommendation{}, nil
	}
	candidates, err := s.advisor.AdvisorCandidates(ctx)
	if err != nil {
		return nil, err
	}
	recs := domain.RecommendRoadmaps(req, candidates)
	s.persistAdvisorAnswers(ctx, userID, req)
	return recs, nil
}

// computeSkillState computes and persists the caller's per-skill state inside tx.
func (s *Service) computeSkillState(ctx context.Context, tx db.Tx, userID uuid.UUID) ([]domain.SkillState, error) {
	rows, err := s.store.ListTopicProgressByUser(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	getTopicSkills := func(roadmapID, topicID uuid.UUID) []uuid.UUID {
		skills, err := s.roadmaps.TopicSkillIDs(ctx, roadmapID, topicID)
		if err != nil {
			return nil
		}
		return skills
	}

	type agg struct {
		level int
		conf  float64
	}
	aggregated := map[uuid.UUID]agg{}
	for _, r := range rows {
		skills := getTopicSkills(r.RoadmapID, r.TopicID)
		level, conf := 0, 0.0
		switch r.Status {
		case domain.TopicDone:
			level, conf = 4, 1.0
		case domain.TopicInProgress:
			level, conf = 2, 0.5
		}
		for _, sid := range skills {
			cur := aggregated[sid]
			if level > cur.level {
				cur.level = level
			}
			if conf > cur.conf {
				cur.conf = conf
			}
			aggregated[sid] = cur
		}
	}
	now := s.clock.Now().UTC()
	for sid, v := range aggregated {
		if err := s.store.UpsertSkillState(ctx, tx, domain.SkillState{
			UserID:     userID,
			SkillID:    sid,
			Level:      v.level,
			Confidence: v.conf,
			Source:     domain.SkillSourceRoadmap,
			UpdatedAt:  now,
		}); err != nil {
			return nil, err
		}
	}
	return s.store.ListSkillState(ctx, tx, userID)
}

// ApplySkillConfidence is the learning.skillstate consumer's effect: it
// upserts the local skill state from a skill_confidence.updated event. The
// event's occurredAt is the row timestamp, so a replay or an older event never
// overwrites a newer row (natural idempotency).
func (s *Service) ApplySkillConfidence(ctx context.Context, tx db.Tx, userID, skillID uuid.UUID, level int, band string, at time.Time) error {
	if userID == uuid.Nil || skillID == uuid.Nil {
		return apperr.BadRequest("skill state needs a student and a skill")
	}
	if level < 0 || level > 4 {
		return apperr.BadRequest("skill level must be between 0 and 4")
	}
	conf, ok := domain.ConfidenceValue(band)
	if !ok {
		return apperr.BadRequest("confidence must be high, medium or low")
	}
	if at.IsZero() {
		at = s.clock.Now().UTC()
	}
	return s.store.UpsertSkillState(ctx, tx, domain.SkillState{
		UserID:     userID,
		SkillID:    skillID,
		Level:      level,
		Confidence: conf,
		Source:     domain.SkillSourceEvidence,
		UpdatedAt:  at.UTC(),
	})
}

// RecomputeSkillState refreshes the roadmap-derived skill state of one user
// inside tx. Evidence-sourced rows are left alone by the store guard.
func (s *Service) RecomputeSkillState(ctx context.Context, tx db.Tx, userID uuid.UUID) error {
	_, err := s.computeSkillState(ctx, tx, userID)
	return err
}

// RoadmapUsers returns the students with progress on a roadmap, for the
// roadmap.published consumer.
func (s *Service) RoadmapUsers(ctx context.Context, tx db.Tx, roadmapID uuid.UUID) ([]uuid.UUID, error) {
	return s.store.ListUserIDsByRoadmap(ctx, tx, roadmapID)
}

// RebuildGapReports recomputes every role's gap report for one student from
// the current skill state and writes the projection. It runs inside the
// consumer's transaction and is natural idempotent.
func (s *Service) RebuildGapReports(ctx context.Context, tx db.Tx, userID uuid.UUID) error {
	if s.roleLister == nil {
		return apperr.Wrap(apperr.KindInternal, "internal_error", "learning: role lister is not wired", nil)
	}
	states, err := s.store.ListSkillState(ctx, tx, userID)
	if err != nil {
		return err
	}
	roles, err := s.roleLister.AllRequirements(ctx)
	if err != nil {
		return err
	}
	now := s.clock.Now().UTC()
	for _, role := range roles {
		report := domain.GapReport{RoleID: role.RoleID, Items: gapItems(role.Skills, states)}
		if err := s.store.UpsertGapReport(ctx, tx, userID, report, now); err != nil {
			return err
		}
	}
	return nil
}

// gapItems builds the sorted gap items of one role from the skill states.
func gapItems(reqs []domain.RoleSkillRequirement, states []domain.SkillState) []domain.GapItem {
	levelMap := make(map[uuid.UUID]int, len(states))
	for _, st := range states {
		levelMap[st.SkillID] = st.Level
	}
	items := make([]domain.GapItem, 0, len(reqs))
	for _, rs := range reqs {
		cur := levelMap[rs.SkillID]
		gap := rs.RequiredLevel - cur
		if gap < 0 {
			gap = 0
		}
		items = append(items, domain.GapItem{
			SkillID:       rs.SkillID,
			RequiredLevel: rs.RequiredLevel,
			CurrentLevel:  cur,
			Gap:           gap,
		})
	}
	return items
}

// ListProgress returns all topic progress rows for a learner.
func (s *Service) ListProgress(ctx context.Context, userID uuid.UUID) ([]domain.TopicProgress, error) {
	var out []domain.TopicProgress
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		v, err := s.store.ListTopicProgressByUser(ctx, tx, userID)
		if err != nil {
			return err
		}
		out = v
		return nil
	})
	if err != nil {
		return nil, Translate(err)
	}
	return out, nil
}

// LatestGapReport returns the newest stored gap report for a learner, or nil.
func (s *Service) LatestGapReport(ctx context.Context, userID uuid.UUID) (*domain.GapReport, error) {
	var out *domain.GapReport
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		rep, ok, err := s.store.LatestGapReport(ctx, tx, userID)
		if err != nil {
			return err
		}
		if ok {
			r := rep
			out = &r
		}
		return nil
	})
	if err != nil {
		return nil, Translate(err)
	}
	return out, nil
}

// GetSkillState computes and returns the caller's per-skill state.
func (s *Service) GetSkillState(ctx context.Context, userID uuid.UUID) ([]domain.SkillState, error) {
	var out []domain.SkillState
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		states, err := s.computeSkillState(ctx, tx, userID)
		if err != nil {
			return err
		}
		out = states
		return nil
	})
	if err != nil {
		return nil, Translate(err)
	}
	return out, nil
}

// GetGapReport computes the gap between the caller's skills and a target role.
func (s *Service) GetGapReport(ctx context.Context, userID, roleID uuid.UUID) (domain.GapReport, error) {
	var out domain.GapReport
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		reqs, err := s.roles.RequiredSkills(ctx, roleID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.ErrRoleNotFound
			}
			return err
		}
		stored, ok, err := s.store.GetGapReport(ctx, tx, userID, roleID)
		if err != nil {
			return err
		}
		if ok {
			out = stored
			return nil
		}
		states, err := s.store.ListSkillState(ctx, tx, userID)
		if err != nil {
			return err
		}
		if len(states) == 0 {
			states, err = s.computeSkillState(ctx, tx, userID)
			if err != nil {
				return err
			}
		}
		report := domain.GapReport{RoleID: roleID, Items: gapItems(reqs, states)}
		if err := s.store.UpsertGapReport(ctx, tx, userID, report, s.clock.Now().UTC()); err != nil {
			return err
		}
		out = report
		return nil
	})
	if err != nil {
		return domain.GapReport{}, Translate(err)
	}
	return out, nil
}

// Streaks computes current and longest streaks from activity days.
func Streaks(days []domain.ActivityDay) (int, int) {
	daySet := map[string]bool{}
	for _, d := range days {
		if d.Count > 0 {
			daySet[d.Day.UTC().Format("2006-01-02")] = true
		}
	}
	longest := 0
	current := 0
	run := 0
	var prev time.Time
	hasPrev := false
	for _, d := range days {
		if d.Count <= 0 {
			run = 0
			hasPrev = false
			continue
		}
		day := d.Day.UTC().Truncate(24 * time.Hour)
		if !hasPrev || day.Sub(prev) == 24*time.Hour {
			run++
		} else if day.Sub(prev) > 24*time.Hour {
			run = 1
		}
		if run > longest {
			longest = run
		}
		prev = day
		hasPrev = true
	}
	today := time.Now().UTC().Truncate(24 * time.Hour)
	cur := 0
	for i := 0; i < 365; i++ {
		day := today.AddDate(0, 0, -i)
		if daySet[day.Format("2006-01-02")] {
			cur++
		} else {
			if i == 0 {
				continue
			}
			break
		}
	}
	if !daySet[today.Format("2006-01-02")] {
		cur = 0
		for i := 1; i <= 365; i++ {
			day := today.AddDate(0, 0, -i)
			if daySet[day.Format("2006-01-02")] {
				cur++
			} else {
				break
			}
		}
	}
	current = cur
	return current, longest
}

// GetDashboard composes the learning dashboard.
func (s *Service) GetDashboard(ctx context.Context, userID uuid.UUID) (domain.Dashboard, error) {
	days, err := s.GetActivity(ctx, userID, 30)
	if err != nil {
		return domain.Dashboard{}, err
	}
	skills, err := s.GetSkillState(ctx, userID)
	if err != nil {
		return domain.Dashboard{}, err
	}
	recs, err := s.AdvisorRecommendations(ctx, userID, domain.AdvisorRequest{})
	if err != nil {
		return domain.Dashboard{}, err
	}
	cur, long := Streaks(days)
	dash := domain.Dashboard{
		Activity: domain.ActivitySummary{
			CurrentStreak: cur,
			LongestStreak: long,
			Days:          days,
		},
		Skills:          skills,
		Recommendations: recs,
	}
	if s.mentoring != nil {
		if bs, err := s.mentoring.UpcomingBookings(ctx, userID, 5); err == nil {
			dash.UpcomingMentoring = bs
		}
		if ais, err := s.mentoring.OpenActionItems(ctx, userID, 10); err == nil {
			dash.OpenActionItems = ais
		}
	}
	return dash, nil
}

// ApplyTopicStatus applies an offline topic status mutation. A matching base
// version updates normally; when the base version is stale, the most recent
// change by server receipt time wins (Backend-System-Design §13).
func (s *Service) ApplyTopicStatus(ctx context.Context, userID, roadmapID, topicID uuid.UUID, status string, baseVersion int) error {
	st := domain.TopicStatus(status)
	if !st.Valid() {
		return apperr.Wrap(apperr.KindValidation, "status_invalid", "unknown status", nil)
	}
	if roadmapID == uuid.Nil || topicID == uuid.Nil {
		return apperr.BadRequest("roadmapId and topicId are required")
	}
	return Translate(s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		existing, err := s.store.GetTopicProgress(ctx, tx, userID, roadmapID, topicID)
		now := s.clock.Now()
		if err != nil {
			p := domain.TopicProgress{
				UserID: userID, RoadmapID: roadmapID, TopicID: topicID,
				Status: st, Version: 1, UpdatedAt: now,
			}
			if _, err := s.store.InsertTopicProgress(ctx, tx, p); err != nil {
				return err
			}
			if st == domain.TopicDone {
				return s.store.RecordActivity(ctx, tx, userID, s.localDay(ctx, userID, now), 1)
			}
			return nil
		}
		// Stale base versions still apply: latest server receipt wins.
		expected := existing.Version
		if baseVersion > 0 && baseVersion == existing.Version {
			expected = baseVersion
		}
		if _, err := s.store.UpdateTopicProgress(ctx, tx, domain.TopicProgress{
			UserID: userID, RoadmapID: roadmapID, TopicID: topicID, Status: st, Note: existing.Note,
		}, expected); err != nil {
			return err
		}
		if st == domain.TopicDone && existing.Status != domain.TopicDone {
			return s.store.RecordActivity(ctx, tx, userID, s.localDay(ctx, userID, now), 1)
		}
		return nil
	}))
}
