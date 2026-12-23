// Package postgres implements the learning module repositories.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	learningdb "github.com/3laa-812/nex/backend/internal/modules/learning/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/learning/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Progress is the learning repository.
type Progress struct{}

// GetTopicProgress implements the learning store.
func (Progress) GetTopicProgress(ctx context.Context, tx db.Tx, userID, roadmapID, topicID uuid.UUID) (domain.TopicProgress, error) {
	row, err := learningdb.New(tx).GetTopicProgress(ctx, learningdb.GetTopicProgressParams{
		UserID:    userID,
		RoadmapID: roadmapID,
		TopicID:   topicID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.TopicProgress{}, domain.ErrProgressNotFound
	}
	if err != nil {
		return domain.TopicProgress{}, err
	}
	return domain.TopicProgress{
		UserID:    row.UserID,
		RoadmapID: row.RoadmapID,
		TopicID:   row.TopicID,
		Status:    domain.TopicStatus(row.Status),
		Note:      row.Note,
		Version:   int(row.Version),
		UpdatedAt: row.UpdatedAt,
	}, nil
}

// ListTopicProgressByRoadmap implements the learning store.
func (Progress) ListTopicProgressByRoadmap(ctx context.Context, tx db.Tx, userID, roadmapID uuid.UUID) ([]domain.TopicProgress, error) {
	rows, err := learningdb.New(tx).ListTopicProgressByRoadmap(ctx, learningdb.ListTopicProgressByRoadmapParams{
		UserID:    userID,
		RoadmapID: roadmapID,
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.TopicProgress, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.TopicProgress{
			UserID:    row.UserID,
			RoadmapID: row.RoadmapID,
			TopicID:   row.TopicID,
			Status:    domain.TopicStatus(row.Status),
			Note:      row.Note,
			Version:   int(row.Version),
			UpdatedAt: row.UpdatedAt,
		})
	}
	return out, nil
}

// InsertTopicProgress implements the learning store.
func (Progress) InsertTopicProgress(ctx context.Context, tx db.Tx, p domain.TopicProgress) (domain.TopicProgress, error) {
	row, err := learningdb.New(tx).InsertTopicProgress(ctx, learningdb.InsertTopicProgressParams{
		UserID:    p.UserID,
		RoadmapID: p.RoadmapID,
		TopicID:   p.TopicID,
		Status:    string(p.Status),
		Note:      p.Note,
	})
	if err != nil {
		return domain.TopicProgress{}, err
	}
	return domain.TopicProgress{
		UserID:    row.UserID,
		RoadmapID: row.RoadmapID,
		TopicID:   row.TopicID,
		Status:    domain.TopicStatus(row.Status),
		Note:      row.Note,
		Version:   int(row.Version),
		UpdatedAt: row.UpdatedAt,
	}, nil
}

// UpdateTopicProgress implements the learning store.
func (Progress) UpdateTopicProgress(ctx context.Context, tx db.Tx, p domain.TopicProgress, expectedVersion int) (domain.TopicProgress, error) {
	row, err := learningdb.New(tx).UpdateTopicProgress(ctx, learningdb.UpdateTopicProgressParams{
		UserID:    p.UserID,
		RoadmapID: p.RoadmapID,
		TopicID:   p.TopicID,
		Version:   int32(expectedVersion), // #nosec G115 -- version is small
		Status:    string(p.Status),
		Note:      p.Note,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.TopicProgress{}, domain.ErrVersionConflict
	}
	if err != nil {
		return domain.TopicProgress{}, err
	}
	return domain.TopicProgress{
		UserID:    row.UserID,
		RoadmapID: row.RoadmapID,
		TopicID:   row.TopicID,
		Status:    domain.TopicStatus(row.Status),
		Note:      row.Note,
		Version:   int(row.Version),
		UpdatedAt: row.UpdatedAt,
	}, nil
}

// RecordActivity implements the learning store.
func (Progress) RecordActivity(ctx context.Context, tx db.Tx, userID uuid.UUID, day time.Time, count int) error {
	return learningdb.New(tx).RecordActivityDay(ctx, learningdb.RecordActivityDayParams{
		UserID: userID,
		Day:    day,
		Count:  int32(count), // #nosec G115 -- count is small
	})
}

// ListActivityDays implements the learning store.
func (Progress) ListActivityDays(ctx context.Context, tx db.Tx, userID uuid.UUID, since time.Time) ([]domain.ActivityDay, error) {
	rows, err := learningdb.New(tx).ListActivityDays(ctx, learningdb.ListActivityDaysParams{
		UserID: userID,
		Day:    since,
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.ActivityDay, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.ActivityDay{
			UserID: row.UserID,
			Day:    row.Day,
			Count:  int(row.Count),
		})
	}
	return out, nil
}

// ListTopicProgressByUser implements the learning store.
func (Progress) ListTopicProgressByUser(ctx context.Context, tx db.Tx, userID uuid.UUID) ([]domain.TopicProgress, error) {
	rows, err := learningdb.New(tx).ListTopicProgressByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.TopicProgress, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.TopicProgress{
			UserID:    row.UserID,
			RoadmapID: row.RoadmapID,
			TopicID:   row.TopicID,
			Status:    domain.TopicStatus(row.Status),
			Note:      row.Note,
			Version:   int(row.Version),
			UpdatedAt: row.UpdatedAt,
		})
	}
	return out, nil
}

// UpsertSkillState implements the learning store. The SQL guard keeps an
// evidence-sourced row from being overwritten by roadmap progress and an older
// write from replacing a newer one.
func (Progress) UpsertSkillState(ctx context.Context, tx db.Tx, s domain.SkillState) error {
	source := s.Source
	if source == "" {
		source = domain.SkillSourceRoadmap
	}
	at := s.UpdatedAt
	if at.IsZero() {
		at = time.Now().UTC()
	}
	return learningdb.New(tx).UpsertSkillState(ctx, learningdb.UpsertSkillStateParams{
		UserID:     s.UserID,
		SkillID:    s.SkillID,
		Level:      int16(s.Level), // #nosec G115 -- level small
		Confidence: s.Confidence,
		Source:     string(source),
		UpdatedAt:  at,
	})
}

// ListUserIDsByRoadmap returns the students with progress on a roadmap.
func (Progress) ListUserIDsByRoadmap(ctx context.Context, tx db.Tx, roadmapID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := learningdb.New(tx).ListUserIDsByRoadmap(ctx, roadmapID)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// GetGapReport returns the stored gap projection of one (student, role).
func (Progress) GetGapReport(ctx context.Context, tx db.Tx, userID, roleID uuid.UUID) (domain.GapReport, bool, error) {
	row, err := learningdb.New(tx).GetGapReport(ctx, learningdb.GetGapReportParams{
		StudentID: userID,
		RoleID:    roleID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.GapReport{}, false, nil
	}
	if err != nil {
		return domain.GapReport{}, false, err
	}
	items := []domain.GapItem{}
	if len(row.Items) > 0 {
		if err := json.Unmarshal(row.Items, &items); err != nil {
			return domain.GapReport{}, false, fmt.Errorf("learning: decode gap report: %w", err)
		}
	}
	return domain.GapReport{RoleID: row.RoleID, Items: items}, true, nil
}

// LatestGapReport returns the newest stored gap projection for a user.
func (Progress) LatestGapReport(ctx context.Context, tx db.Tx, userID uuid.UUID) (domain.GapReport, bool, error) {
	row, err := learningdb.New(tx).LatestGapReport(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.GapReport{}, false, nil
	}
	if err != nil {
		return domain.GapReport{}, false, err
	}
	items := []domain.GapItem{}
	if len(row.Items) > 0 {
		if err := json.Unmarshal(row.Items, &items); err != nil {
			return domain.GapReport{}, false, fmt.Errorf("learning: decode gap report: %w", err)
		}
	}
	return domain.GapReport{RoleID: row.RoleID, Items: items}, true, nil
}

// UpsertGapReport writes the gap projection of one (student, role).
func (Progress) UpsertGapReport(ctx context.Context, tx db.Tx, studentID uuid.UUID, report domain.GapReport, computedAt time.Time) error {
	items := report.Items
	if items == nil {
		items = []domain.GapItem{}
	}
	raw, err := json.Marshal(items)
	if err != nil {
		return fmt.Errorf("learning: encode gap report: %w", err)
	}
	return learningdb.New(tx).UpsertGapReport(ctx, learningdb.UpsertGapReportParams{
		StudentID:  studentID,
		RoleID:     report.RoleID,
		Items:      raw,
		ComputedAt: computedAt,
	})
}

// ListSkillState implements the learning store.
func (Progress) ListSkillState(ctx context.Context, tx db.Tx, userID uuid.UUID) ([]domain.SkillState, error) {
	rows, err := learningdb.New(tx).ListSkillState(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.SkillState, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.SkillState{
			UserID:     row.UserID,
			SkillID:    row.SkillID,
			Level:      int(row.Level),
			Confidence: row.Confidence,
			UpdatedAt:  row.UpdatedAt,
		})
	}
	return out, nil
}

func toStudentRoadmap(row learningdb.LearningStudentRoadmap) domain.StudentRoadmap {
	rm := domain.StudentRoadmap{
		ID: row.ID, UserID: row.StudentID, RoadmapID: row.RoadmapID,
		RoadmapVersion: int(row.RoadmapVersion), Status: row.Status,
		CreatedAt: row.CreatedAt,
	}
	if row.TargetDate.Valid {
		t := row.TargetDate.Time
		rm.TargetDate = &t
	}
	return rm
}

// GetActiveStudentRoadmap implements the learning store.
func (Progress) GetActiveStudentRoadmap(ctx context.Context, tx db.Tx, userID, roadmapID uuid.UUID) (domain.StudentRoadmap, error) {
	row, err := learningdb.New(tx).GetActiveStudentRoadmap(ctx, learningdb.GetActiveStudentRoadmapParams{
		StudentID: userID, RoadmapID: roadmapID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.StudentRoadmap{}, domain.ErrProgressNotFound
	}
	if err != nil {
		return domain.StudentRoadmap{}, err
	}
	return toStudentRoadmap(row), nil
}

// GetStudentRoadmap implements the learning store.
func (Progress) GetStudentRoadmap(ctx context.Context, tx db.Tx, userID, roadmapID uuid.UUID) (domain.StudentRoadmap, error) {
	row, err := learningdb.New(tx).GetStudentRoadmap(ctx, learningdb.GetStudentRoadmapParams{
		StudentID: userID, RoadmapID: roadmapID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.StudentRoadmap{}, domain.ErrProgressNotFound
	}
	if err != nil {
		return domain.StudentRoadmap{}, err
	}
	return toStudentRoadmap(row), nil
}

// ListStudentRoadmaps implements the learning store.
func (Progress) ListStudentRoadmaps(ctx context.Context, tx db.Tx, userID uuid.UUID) ([]domain.StudentRoadmap, error) {
	rows, err := learningdb.New(tx).ListStudentRoadmaps(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.StudentRoadmap, 0, len(rows))
	for _, row := range rows {
		out = append(out, toStudentRoadmap(row))
	}
	return out, nil
}

// InsertStudentRoadmap inserts an active roadmap, or returns the active one.
func (Progress) InsertStudentRoadmap(ctx context.Context, tx db.Tx, rm domain.StudentRoadmap) (domain.StudentRoadmap, bool, error) {
	q := learningdb.New(tx)
	var target pgtype.Date
	if rm.TargetDate != nil {
		target = pgtype.Date{Time: *rm.TargetDate, Valid: true}
	}
	row, err := q.InsertStudentRoadmap(ctx, learningdb.InsertStudentRoadmapParams{
		ID: rm.ID, StudentID: rm.UserID, RoadmapID: rm.RoadmapID,
		RoadmapVersion: int32(rm.RoadmapVersion), TargetDate: target, //nolint:gosec // bounded by roadmap version
	})
	if errors.Is(err, pgx.ErrNoRows) {
		existing, gerr := q.GetActiveStudentRoadmap(ctx, learningdb.GetActiveStudentRoadmapParams{
			StudentID: rm.UserID, RoadmapID: rm.RoadmapID,
		})
		if gerr != nil {
			return domain.StudentRoadmap{}, false, gerr
		}
		return toStudentRoadmap(existing), false, nil
	}
	if err != nil {
		return domain.StudentRoadmap{}, false, err
	}
	return toStudentRoadmap(row), true, nil
}

// GetTopicNoteByClient implements the learning store.
func (Progress) GetTopicNoteByClient(ctx context.Context, tx db.Tx, userID, clientID uuid.UUID) (domain.TopicNote, error) {
	row, err := learningdb.New(tx).GetTopicNoteByClient(ctx, learningdb.GetTopicNoteByClientParams{
		StudentID: userID, ClientID: clientID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.TopicNote{}, domain.ErrProgressNotFound
	}
	if err != nil {
		return domain.TopicNote{}, err
	}
	return domain.TopicNote{
		ID: row.ID, UserID: row.StudentID, TopicID: row.TopicID,
		Body: row.Body, ClientID: row.ClientID, CreatedAt: row.CreatedAt,
	}, nil
}

// InsertTopicNote appends a note idempotently by client id.
func (Progress) InsertTopicNote(ctx context.Context, tx db.Tx, note domain.TopicNote) (domain.TopicNote, bool, error) {
	q := learningdb.New(tx)
	row, err := q.InsertTopicNote(ctx, learningdb.InsertTopicNoteParams{
		ID: note.ID, StudentID: note.UserID, TopicID: note.TopicID,
		Body: note.Body, ClientID: note.ClientID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		existing, gerr := q.GetTopicNoteByClient(ctx, learningdb.GetTopicNoteByClientParams{
			StudentID: note.UserID, ClientID: note.ClientID,
		})
		if gerr != nil {
			return domain.TopicNote{}, false, gerr
		}
		return domain.TopicNote{
			ID: existing.ID, UserID: existing.StudentID, TopicID: existing.TopicID,
			Body: existing.Body, ClientID: existing.ClientID, CreatedAt: existing.CreatedAt,
		}, false, nil
	}
	if err != nil {
		return domain.TopicNote{}, false, err
	}
	return domain.TopicNote{
		ID: row.ID, UserID: row.StudentID, TopicID: row.TopicID,
		Body: row.Body, ClientID: row.ClientID, CreatedAt: row.CreatedAt,
	}, true, nil
}

// UpsertAdvisorAnswers implements the learning store.
func (Progress) UpsertAdvisorAnswers(ctx context.Context, tx db.Tx, userID uuid.UUID, answers []byte) error {
	return learningdb.New(tx).UpsertAdvisorAnswers(ctx, learningdb.UpsertAdvisorAnswersParams{
		StudentID: userID, Answers: answers,
	})
}

// UpsertStreakState implements the learning store.
func (Progress) UpsertStreakState(ctx context.Context, tx db.Tx, userID uuid.UUID, streak domain.Streak, resetAt time.Time) error {
	var last pgtype.Date
	if streak.LastDay != nil {
		last = pgtype.Date{Time: *streak.LastDay, Valid: true}
	}
	return learningdb.New(tx).UpsertStreakState(ctx, learningdb.UpsertStreakStateParams{
		StudentID: userID, CurrentDays: int32(streak.Current), // #nosec G115 -- small
		LongestDays:    int32(streak.Longest), // #nosec G115 -- small
		LastDay:        last,
		FreezesLeft:    int16(streak.FreezesLeft), // #nosec G115 -- bounded 0..2
		FreezesResetAt: pgtype.Date{Time: resetAt, Valid: true},
	})
}

// ListActivityUserIDs implements the learning store.
func (Progress) ListActivityUserIDs(ctx context.Context, tx db.Tx) ([]uuid.UUID, error) {
	return learningdb.New(tx).ListActivityUserIDs(ctx)
}

// GetStreakState reads the stored streak projection.
func (Progress) GetStreakState(ctx context.Context, tx db.Tx, userID uuid.UUID) (domain.Streak, bool, error) {
	row, err := learningdb.New(tx).GetStreakState(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Streak{}, false, nil
	}
	if err != nil {
		return domain.Streak{}, false, err
	}
	streak := domain.Streak{
		Current: int(row.CurrentDays), Longest: int(row.LongestDays),
		FreezesLeft: int(row.FreezesLeft),
	}
	if row.LastDay.Valid {
		t := row.LastDay.Time
		streak.LastDay = &t
	}
	if row.FreezesResetAt.Valid {
		t := row.FreezesResetAt.Time
		streak.ResetAt = &t
	}
	return streak, true, nil
}
