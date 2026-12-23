//go:build integration

package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	evidencepg "github.com/3laa-812/nex/backend/internal/modules/evidence/adapters/postgres"
	evidenceapp "github.com/3laa-812/nex/backend/internal/modules/evidence/app"
	evidencedomain "github.com/3laa-812/nex/backend/internal/modules/evidence/domain"
	missionpg "github.com/3laa-812/nex/backend/internal/modules/mission/adapters/postgres"
	missionapp "github.com/3laa-812/nex/backend/internal/modules/mission/app"
	missiondomain "github.com/3laa-812/nex/backend/internal/modules/mission/domain"
	verifypg "github.com/3laa-812/nex/backend/internal/modules/verify/adapters/postgres"
	verifyapp "github.com/3laa-812/nex/backend/internal/modules/verify/app"
	verifydomain "github.com/3laa-812/nex/backend/internal/modules/verify/domain"
	"github.com/3laa-812/nex/backend/internal/platform/clock"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/ids"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

type fakeRubricReader struct{ rubric verifydomain.Rubric }

func (f fakeRubricReader) GetRubric(_ context.Context, id uuid.UUID) (verifydomain.Rubric, error) {
	if id != f.rubric.ID {
		return verifydomain.Rubric{}, verifydomain.ErrRubricNotFound
	}
	return f.rubric, nil
}

type fakePeerDirectory struct{ svc *evidenceapp.Service }

func (f fakePeerDirectory) EligiblePeers(ctx context.Context, tx db.Tx, skillIDs []uuid.UUID, limit int) ([]uuid.UUID, error) {
	return f.svc.EligiblePeers(ctx, tx, skillIDs, limit)
}

type fakeSnapshotLinker struct{}

func (fakeSnapshotLinker) SnapshotURL(_ context.Context, key string) (string, time.Time, error) {
	return "https://example.test/" + key, time.Now().UTC().Add(time.Hour), nil
}

type missionAdapter struct {
	svc           *missionapp.Service
	failAfterMark bool
	err           error
}

func (a missionAdapter) ReviewContext(ctx context.Context, tx db.Tx, submissionID uuid.UUID) (verifydomain.ReviewContext, error) {
	rc, err := a.svc.ReviewContext(ctx, tx, submissionID)
	if err != nil {
		if errors.Is(err, missiondomain.ErrSubmissionNotFound) {
			return verifydomain.ReviewContext{}, verifydomain.ErrSubmissionNotFound
		}
		return verifydomain.ReviewContext{}, err
	}
	return verifydomain.ReviewContext{
		SubmissionID: rc.SubmissionID,
		MissionID:    rc.MissionID,
		MissionTitle: rc.MissionTitle,
		StudentID:    rc.StudentID,
		TeamID:       rc.TeamID,
		Attempt:      rc.Attempt,
		State:        string(rc.State),
		Summary:      rc.Summary,
		RepoURL:      rc.RepoURL,
		CommitSHA:    rc.CommitSHA,
		SnapshotKey:  rc.SnapshotKey,
		SubmittedAt:  rc.SubmittedAt,
		RubricID:     rc.RubricID,
		Difficulty:   rc.Difficulty,
		SkillIDs:     rc.SkillIDs,
		Contributors: rc.Contributors,
	}, nil
}

func (a missionAdapter) TeamMembers(ctx context.Context, tx db.Tx, teamID uuid.UUID) ([]uuid.UUID, error) {
	return a.svc.TeamMemberIDs(ctx, tx, teamID)
}

func (a missionAdapter) PreviousSubmissionIDs(ctx context.Context, tx db.Tx, missionID, studentID, excludeID uuid.UUID) ([]uuid.UUID, error) {
	return a.svc.PreviousSubmissionIDs(ctx, tx, missionID, studentID, excludeID)
}

func (a missionAdapter) AwaitingReview(ctx context.Context, tx db.Tx, limit int) ([]verifyapp.SubmissionInfo, error) {
	items, err := a.svc.AwaitingReview(ctx, tx, limit)
	if err != nil {
		return nil, err
	}
	out := make([]verifyapp.SubmissionInfo, 0, len(items))
	for _, it := range items {
		out = append(out, verifyapp.SubmissionInfo{
			ID: it.ID, MissionID: it.MissionID, StudentID: it.StudentID,
			TeamID: it.TeamID, Attempt: it.Attempt, SkillIDs: it.SkillIDs,
		})
	}
	return out, nil
}

func (a missionAdapter) MarkInReview(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error) {
	return a.svc.MarkInReview(ctx, tx, id)
}

func (a missionAdapter) ResetToSubmitted(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error) {
	return a.svc.ResetToSubmitted(ctx, tx, id)
}

func (a missionAdapter) MarkReviewed(ctx context.Context, tx db.Tx, submissionID uuid.UUID, state string) (bool, error) {
	ok, err := a.svc.MarkReviewed(ctx, tx, submissionID, state)
	if a.failAfterMark {
		return false, a.err
	}
	return ok, err
}

func (a missionAdapter) ReviewArtifacts(ctx context.Context, tx db.Tx, submissionID uuid.UUID) ([]verifydomain.Artifact, error) {
	items, err := a.svc.ReviewArtifacts(ctx, tx, submissionID)
	if err != nil {
		return nil, err
	}
	out := make([]verifydomain.Artifact, 0, len(items))
	for _, it := range items {
		out = append(out, verifydomain.Artifact{MediaID: it.MediaID, DeliverableKey: it.DeliverableKey})
	}
	return out, nil
}

func (a missionAdapter) ReviewProcessLog(ctx context.Context, tx db.Tx, submissionID uuid.UUID, limit int) ([]verifydomain.ProcessLogEntry, error) {
	items, err := a.svc.ReviewProcessLog(ctx, tx, submissionID, limit)
	if err != nil {
		return nil, err
	}
	out := make([]verifydomain.ProcessLogEntry, 0, len(items))
	for _, it := range items {
		out = append(out, verifydomain.ProcessLogEntry{
			ID:           it.ID,
			SubmissionID: it.SubmissionID,
			AuthorID:     it.AuthorID,
			ClientID:     it.ClientID,
			Kind:         string(it.Kind),
			Text:         it.Body.Text,
			CreatedAt:    it.CreatedAt,
		})
	}
	return out, nil
}

type evidenceAdapter struct {
	svc       *evidenceapp.Service
	failAfter int
	calls     int
	err       error
}

func (a *evidenceAdapter) Record(ctx context.Context, tx db.Tx, in verifyapp.EvidenceInput) (uuid.UUID, error) {
	a.calls++
	item, err := a.svc.Record(ctx, tx, evidencedomain.RecordInput{
		StudentID:    in.StudentID,
		SkillID:      in.SkillID,
		Kind:         evidencedomain.Kind(in.Kind),
		ReviewID:     in.ReviewID,
		SubmissionID: in.SubmissionID,
		ReviewerID:   in.ReviewerID,
		Level:        evidencedomain.Level(in.Level),
		OccurredAt:   in.OccurredAt,
		Content:      in.Content,
	}, nil)
	if err != nil {
		return uuid.Nil, err
	}
	if a.failAfter > 0 && a.calls >= a.failAfter {
		return uuid.Nil, a.err
	}
	return item.ID, nil
}

type reviewFixture struct {
	pool         *pgxpool.Pool
	runner       db.TxRunner
	svc          *verifyapp.Service
	mission      *missionAdapter
	evidence     *evidenceAdapter
	rubric       verifydomain.Rubric
	submissionID uuid.UUID
	reviewerID   uuid.UUID
	assignmentID uuid.UUID
	studentID    uuid.UUID
	teammateID   uuid.UUID
	otherID      uuid.UUID
	skillA       uuid.UUID
	skillB       uuid.UUID
}

func newReviewFixture(t *testing.T, difficulty int, team bool) *reviewFixture {
	t.Helper()
	pool := testkit.NewPostgres(t)
	runner := db.NewRunner(pool)
	ctx := context.Background()

	missionStore := missionpg.NewStore(pool)
	missionSvc := missionapp.NewService(missionStore, missionapp.Options{
		Tx:          runner,
		Submissions: missionStore,
		ProcessLog:  missionStore,
		Events:      missionpg.NewEventAppender(),
		Clock:       clock.System{},
		IDs:         ids.V7{},
	})
	evidenceStore := evidencepg.NewStore(pool)
	evidenceSvc := evidenceapp.NewService(evidenceapp.Options{
		Tx:     runner,
		Repo:   evidenceStore,
		Peers:  evidenceStore,
		Events: evidencepg.NewEventAppender(),
		Clock:  clock.System{},
		IDs:    ids.V7{},
	})
	verifyStore := verifypg.NewStore(pool)

	f := &reviewFixture{
		pool:         pool,
		runner:       runner,
		submissionID: uuid.New(),
		reviewerID:   uuid.New(),
		assignmentID: uuid.New(),
		studentID:    uuid.New(),
		teammateID:   uuid.New(),
		otherID:      uuid.New(),
		skillA:       uuid.New(),
		skillB:       uuid.New(),
	}
	missionID := uuid.New()
	teamID := uuid.New()
	f.rubric = verifydomain.Rubric{
		ID:      uuid.New(),
		Slug:    "review-rubric",
		Version: 1,
		Title:   map[string]string{"ar": "معيار", "en": "Rubric"},
		Status:  "published",
		Criteria: []verifydomain.RubricCriterion{
			{Key: "design", Label: map[string]string{"en": "Design"}, SkillID: f.skillA, Weight: 3, Levels: []verifydomain.RubricLevel{{Score: 2, Description: map[string]string{"en": "Good"}}}},
			{Key: "tests", Label: map[string]string{"en": "Tests"}, SkillID: f.skillA, Weight: 1},
			{Key: "docs", Label: map[string]string{"en": "Docs"}, SkillID: f.skillB, Weight: 2},
			{Key: "demo", Label: map[string]string{"en": "Demo"}, SkillID: f.skillB, Weight: 2},
		},
	}

	kind := "individual"
	teamMin, teamMax := 1, 1
	var teamIDPtr *uuid.UUID
	if team {
		kind = "team"
		teamMin, teamMax = 2, 3
		teamIDPtr = &teamID
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO mission.missions
			(id, slug, title, brief, kind, team_min, team_max, difficulty,
			 est_hours, skill_ids, rubric_id, deliverables, status)
		VALUES ($1, $2, '{"ar":"مهمة","en":"Mission Title"}', '{"en":"B"}', $3, $4, $5, $6, 4,
			ARRAY[$7,$8]::uuid[], $9, '[]', 'published')`,
		missionID, "review-"+missionID.String(), kind, teamMin, teamMax, difficulty,
		f.skillA, f.skillB, f.rubric.ID)
	require.NoError(t, err)

	if team {
		_, err = pool.Exec(ctx, `
			INSERT INTO mission.teams (id, mission_id, name, created_by, max_members, member_count)
			VALUES ($1, $2, 'Team', $3, 3, 3)`, teamID, missionID, f.studentID)
		require.NoError(t, err)
		_, err = pool.Exec(ctx, `
			INSERT INTO mission.team_members (team_id, student_id)
			VALUES ($1, $2), ($1, $3), ($1, $4)`, teamID, f.studentID, f.teammateID, f.otherID)
		require.NoError(t, err)
		// Only the teammate has a process-log entry; otherID is not a contributor.
		_, err = pool.Exec(ctx, `
			INSERT INTO mission.process_log
				(id, submission_id, author_id, client_id, kind, body, created_at)
			VALUES ($1, $2, $3, $4, 'note', '{"text":"helped"}', now())`,
			uuid.New(), f.submissionID, f.teammateID, uuid.New())
		require.NoError(t, err)
	}

	_, err = pool.Exec(ctx, `
		INSERT INTO mission.submissions
			(id, mission_id, team_id, submitted_by, state, summary, repo_url, commit_sha,
			 snapshot_key, attempt, submitted_at)
		VALUES ($1, $2, $3, $4, 'in_review', 'summary', 'https://github.com/a/b',
			'0123456789abcdef', 'snapshots/s/c.tar.gz', 1, now())`,
		f.submissionID, missionID, teamIDPtr, f.studentID)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `
		INSERT INTO mission.submission_artifacts (submission_id, media_id, deliverable_key)
		VALUES ($1, $2, 'repo')`, f.submissionID, uuid.New())
	require.NoError(t, err)

	_, err = pool.Exec(ctx, `
		INSERT INTO verify.reviewers (user_id, weekly_cap, active, kind)
		VALUES ($1, 5, true, 'mentor')`, f.reviewerID)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `
		INSERT INTO verify.assignments
			(id, submission_id, reviewer_id, reviewer_kind, state, assigned_at, due_at)
		VALUES ($1, $2, $3, 'mentor', 'assigned', now(), now() + interval '5 days')`,
		f.assignmentID, f.submissionID, f.reviewerID)
	require.NoError(t, err)

	f.mission = &missionAdapter{svc: missionSvc}
	f.evidence = &evidenceAdapter{svc: evidenceSvc}
	f.svc = verifyapp.New(verifyapp.Deps{
		Tx:            runner,
		Store:         verifyStore,
		Events:        verifypg.NewEventAppender(),
		Mission:       f.mission,
		ReviewMission: f.mission,
		Rubrics:       fakeRubricReader{rubric: f.rubric},
		Evidence:      f.evidence,
		Peers:         fakePeerDirectory{svc: evidenceSvc},
		Snapshots:     fakeSnapshotLinker{},
		Clock:         clock.System{},
		IDs:           ids.V7{},
	})
	return f
}

func (f *reviewFixture) verifiedInput() verifydomain.ReviewInput {
	return verifydomain.ReviewInput{
		RubricID: f.rubric.ID,
		Scores: []verifydomain.ReviewScore{
			{CriterionKey: "design", Score: 3},
			{CriterionKey: "tests", Score: 3},
			{CriterionKey: "docs", Score: 2},
			{CriterionKey: "demo", Score: 3},
		},
		Verdict: verifydomain.VerdictVerified,
	}
}

func (f *reviewFixture) counts(t *testing.T) (reviews, evidence, events int, submissionState, assignmentState string) {
	t.Helper()
	ctx := context.Background()
	require.NoError(t, f.pool.QueryRow(ctx, `SELECT COUNT(*) FROM verify.reviews WHERE submission_id = $1`, f.submissionID).Scan(&reviews))
	require.NoError(t, f.pool.QueryRow(ctx, `SELECT COUNT(*) FROM evidence.evidence_items WHERE submission_id = $1`, f.submissionID).Scan(&evidence))
	require.NoError(t, f.pool.QueryRow(ctx, `SELECT COUNT(*) FROM platform.outbox WHERE type = 'verification.completed'`).Scan(&events))
	require.NoError(t, f.pool.QueryRow(ctx, `SELECT state FROM mission.submissions WHERE id = $1`, f.submissionID).Scan(&submissionState))
	require.NoError(t, f.pool.QueryRow(ctx, `SELECT state FROM verify.assignments WHERE id = $1`, f.assignmentID).Scan(&assignmentState))
	return
}

func TestSubmitReviewCreatesEvidenceAndMovesSubmission(t *testing.T) {
	f := newReviewFixture(t, 1, true)
	ctx := context.Background()

	result, err := f.svc.SubmitReview(ctx, f.submissionID, f.reviewerID, f.verifiedInput())
	require.NoError(t, err)
	require.Equal(t, "verified", result.SubmissionState)
	require.Equal(t, 4, result.EvidenceCreated, "two skills for the student and the contributing teammate")

	reviews, evidence, events, submissionState, assignmentState := f.counts(t)
	require.Equal(t, 1, reviews)
	require.Equal(t, 4, evidence)
	require.Equal(t, 1, events)
	require.Equal(t, "verified", submissionState)
	require.Equal(t, "completed", assignmentState)

	// Difficulty 1 caps the level at 2 even though skill A averaged 3.0.
	rows, err := f.pool.Query(ctx, `
		SELECT student_id, skill_id, level, kind
		FROM evidence.evidence_items WHERE submission_id = $1`, f.submissionID)
	require.NoError(t, err)
	defer rows.Close()
	students := map[uuid.UUID]bool{}
	for rows.Next() {
		var student, skill uuid.UUID
		var level int
		var kind string
		require.NoError(t, rows.Scan(&student, &skill, &level, &kind))
		students[student] = true
		require.Equal(t, "mentor_review", kind)
		if skill == f.skillA {
			require.Equal(t, 2, level, "difficulty 1 caps level at 2")
		} else {
			require.Equal(t, 2, level)
		}
	}
	require.NoError(t, rows.Err())
	require.True(t, students[f.studentID])
	require.True(t, students[f.teammateID])
	require.False(t, students[f.otherID], "a teammate without a process-log entry is not credited")
}

func TestSubmitReviewNeedsRevisionCreatesNoEvidence(t *testing.T) {
	f := newReviewFixture(t, 3, false)
	ctx := context.Background()
	feedback := "Add tests and explain the design."
	result, err := f.svc.SubmitReview(ctx, f.submissionID, f.reviewerID, verifydomain.ReviewInput{
		RubricID: f.rubric.ID,
		Scores: []verifydomain.ReviewScore{
			{CriterionKey: "design", Score: 1},
			{CriterionKey: "tests", Score: 1},
			{CriterionKey: "docs", Score: 1},
			{CriterionKey: "demo", Score: 1},
		},
		Verdict:  verifydomain.VerdictNeedsRevision,
		Feedback: &feedback,
	})
	require.NoError(t, err)
	require.Equal(t, "needs_revision", result.SubmissionState)
	require.Equal(t, 0, result.EvidenceCreated)
	reviews, evidence, events, submissionState, assignmentState := f.counts(t)
	require.Equal(t, 1, reviews)
	require.Equal(t, 0, evidence)
	require.Equal(t, 1, events)
	require.Equal(t, "needs_revision", submissionState)
	require.Equal(t, "completed", assignmentState)
}

func TestSubmitReviewEvidenceFailureRollsBackAll(t *testing.T) {
	f := newReviewFixture(t, 3, false)
	f.evidence.failAfter = 1
	f.evidence.err = errors.New("evidence write failed")
	ctx := context.Background()

	_, err := f.svc.SubmitReview(ctx, f.submissionID, f.reviewerID, f.verifiedInput())
	require.Error(t, err)
	require.GreaterOrEqual(t, f.evidence.calls, 1, "the first evidence insert ran before the failure")

	reviews, evidence, events, submissionState, assignmentState := f.counts(t)
	require.Equal(t, 0, reviews, "review row rolled back")
	require.Equal(t, 0, evidence, "evidence rows rolled back")
	require.Equal(t, 0, events, "verification.completed rolled back")
	require.Equal(t, "in_review", submissionState, "submission state rolled back")
	require.Equal(t, "assigned", assignmentState, "assignment state rolled back")
}

func TestSubmitReviewMissionFailureRollsBackAll(t *testing.T) {
	f := newReviewFixture(t, 3, false)
	f.mission.failAfterMark = true
	f.mission.err = errors.New("mission state write failed")
	ctx := context.Background()

	_, err := f.svc.SubmitReview(ctx, f.submissionID, f.reviewerID, f.verifiedInput())
	require.Error(t, err)

	reviews, evidence, events, submissionState, assignmentState := f.counts(t)
	require.Equal(t, 0, reviews, "review row rolled back")
	require.Equal(t, 0, evidence, "evidence rows rolled back")
	require.Equal(t, 0, events, "verification.completed rolled back")
	require.Equal(t, "in_review", submissionState, "submission state rolled back")
	require.Equal(t, "assigned", assignmentState, "assignment state rolled back")
}

func TestReviewerQueueAndAssignmentDetail(t *testing.T) {
	f := newReviewFixture(t, 2, true)
	ctx := context.Background()

	page, err := f.svc.ListReviewerQueue(ctx, f.reviewerID, "", "", 20)
	require.NoError(t, err)
	require.Len(t, page.Items, 1)
	item := page.Items[0]
	require.Equal(t, f.assignmentID, item.ID)
	require.Equal(t, f.submissionID, item.SubmissionID)
	require.Equal(t, "Mission Title", item.MissionTitle)
	require.Equal(t, "in_review", item.SubmissionState)
	require.Equal(t, 2, item.Difficulty)
	require.Nil(t, page.NextCursor)

	// A different reviewer sees an empty queue and cannot open the assignment.
	otherReviewer := uuid.New()
	empty, err := f.svc.ListReviewerQueue(ctx, otherReviewer, "", "", 20)
	require.NoError(t, err)
	require.Empty(t, empty.Items)
	_, err = f.svc.GetReviewerAssignment(ctx, otherReviewer, f.assignmentID)
	require.Error(t, err)

	detail, err := f.svc.GetReviewerAssignment(ctx, f.reviewerID, f.assignmentID)
	require.NoError(t, err)
	require.Equal(t, "Mission Title", detail.MissionTitle)
	require.Equal(t, "in_review", detail.SubmissionState)
	require.Equal(t, "snapshots/s/c.tar.gz", *detail.Snapshot.SnapshotKey)
	require.NotNil(t, detail.Snapshot.SnapshotURL)
	require.Contains(t, *detail.Snapshot.SnapshotURL, "snapshots/s/c.tar.gz")
	require.Equal(t, "https://github.com/a/b", *detail.Snapshot.RepoURL)
	require.Equal(t, "0123456789abcdef", *detail.Snapshot.CommitSHA)
	require.Equal(t, "summary", *detail.Snapshot.Summary)
	require.Len(t, detail.Snapshot.Artifacts, 1)
	require.Len(t, detail.ProcessLog, 1)
	require.Equal(t, "helped", detail.ProcessLog[0].Text)
	require.Equal(t, f.rubric.ID, detail.Rubric.ID)
	require.Len(t, detail.Rubric.Criteria, 4)
	require.Equal(t, "Rubric", detail.Rubric.Title["en"])
}

func newPeerReviewFixture(t *testing.T) (*reviewFixture, uuid.UUID, uuid.UUID) {
	t.Helper()
	f := newReviewFixture(t, 3, false)
	ctx := context.Background()
	// Replace the mentor assignment with a pair of active peer assignments.
	_, err := f.pool.Exec(ctx, `DELETE FROM verify.assignments WHERE id = $1`, f.assignmentID)
	require.NoError(t, err)
	peer1, peer2 := uuid.New(), uuid.New()
	_, err = f.pool.Exec(ctx, `
		INSERT INTO verify.reviewers (user_id, weekly_cap, active, kind)
		VALUES ($1, 5, true, 'peer'), ($2, 5, true, 'peer')`, peer1, peer2)
	require.NoError(t, err)
	_, err = f.pool.Exec(ctx, `
		INSERT INTO verify.assignments
			(id, submission_id, reviewer_id, reviewer_kind, state, assigned_at, due_at)
		VALUES
			($1, $3, $4, 'peer', 'assigned', now(), now() + interval '5 days'),
			($2, $3, $5, 'peer', 'assigned', now(), now() + interval '5 days')`,
		uuid.New(), uuid.New(), f.submissionID, peer1, peer2)
	require.NoError(t, err)
	return f, peer1, peer2
}

func needsRevisionInput(rubricID uuid.UUID) verifydomain.ReviewInput {
	feedback := "Add tests and explain the design."
	return verifydomain.ReviewInput{
		RubricID: rubricID,
		Scores: []verifydomain.ReviewScore{
			{CriterionKey: "design", Score: 1},
			{CriterionKey: "tests", Score: 1},
			{CriterionKey: "docs", Score: 1},
			{CriterionKey: "demo", Score: 1},
		},
		Verdict:  verifydomain.VerdictNeedsRevision,
		Feedback: &feedback,
	}
}

func TestPeerReviewsAgreeAndCreatePeerEvidence(t *testing.T) {
	f, peer1, peer2 := newPeerReviewFixture(t)
	ctx := context.Background()

	first, err := f.svc.SubmitReview(ctx, f.submissionID, peer1, f.verifiedInput())
	require.NoError(t, err)
	require.Equal(t, "in_review", first.SubmissionState)
	require.Equal(t, 0, first.EvidenceCreated)

	var state string
	var evidence int
	require.NoError(t, f.pool.QueryRow(ctx, `SELECT state FROM mission.submissions WHERE id = $1`, f.submissionID).Scan(&state))
	require.Equal(t, "in_review", state)
	require.NoError(t, f.pool.QueryRow(ctx, `SELECT COUNT(*) FROM evidence.evidence_items WHERE submission_id = $1`, f.submissionID).Scan(&evidence))
	require.Equal(t, 0, evidence, "one peer review is pending and creates no evidence")

	second, err := f.svc.SubmitReview(ctx, f.submissionID, peer2, f.verifiedInput())
	require.NoError(t, err)
	require.Equal(t, "verified", second.SubmissionState)
	require.Equal(t, 2, second.EvidenceCreated)

	require.NoError(t, f.pool.QueryRow(ctx, `SELECT state FROM mission.submissions WHERE id = $1`, f.submissionID).Scan(&state))
	require.Equal(t, "verified", state)
	var peerKinds int
	require.NoError(t, f.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM evidence.evidence_items WHERE submission_id = $1 AND kind = 'peer_review'`, f.submissionID).Scan(&peerKinds))
	require.Equal(t, 2, peerKinds)
	var completed int
	require.NoError(t, f.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM verify.assignments WHERE submission_id = $1 AND state = 'completed'`, f.submissionID).Scan(&completed))
	require.Equal(t, 2, completed)
}

func TestPeerDisagreementEscalatesToMentor(t *testing.T) {
	f, peer1, peer2 := newPeerReviewFixture(t)
	ctx := context.Background()

	first, err := f.svc.SubmitReview(ctx, f.submissionID, peer1, f.verifiedInput())
	require.NoError(t, err)
	require.Equal(t, "in_review", first.SubmissionState)

	second, err := f.svc.SubmitReview(ctx, f.submissionID, peer2, needsRevisionInput(f.rubric.ID))
	require.NoError(t, err)
	require.Equal(t, "in_review", second.SubmissionState, "a mentor assignment is requested")
	require.Equal(t, 0, second.EvidenceCreated)

	var state string
	require.NoError(t, f.pool.QueryRow(ctx, `SELECT state FROM mission.submissions WHERE id = $1`, f.submissionID).Scan(&state))
	require.Equal(t, "in_review", state)
	var mentorAssignments int
	require.NoError(t, f.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM verify.assignments WHERE submission_id = $1 AND reviewer_kind = 'mentor' AND reviewer_id = $2 AND state = 'assigned'`,
		f.submissionID, f.reviewerID).Scan(&mentorAssignments))
	require.Equal(t, 1, mentorAssignments)
	var evidence int
	require.NoError(t, f.pool.QueryRow(ctx, `SELECT COUNT(*) FROM evidence.evidence_items WHERE submission_id = $1`, f.submissionID).Scan(&evidence))
	require.Equal(t, 0, evidence, "a disagreement creates no evidence")

	// The mentor review is final and creates mentor evidence.
	final, err := f.svc.SubmitReview(ctx, f.submissionID, f.reviewerID, f.verifiedInput())
	require.NoError(t, err)
	require.Equal(t, "verified", final.SubmissionState)
	require.Equal(t, 2, final.EvidenceCreated)
	require.NoError(t, f.pool.QueryRow(ctx, `SELECT state FROM mission.submissions WHERE id = $1`, f.submissionID).Scan(&state))
	require.Equal(t, "verified", state)
	var mentorKinds int
	require.NoError(t, f.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM evidence.evidence_items WHERE submission_id = $1 AND kind = 'mentor_review'`, f.submissionID).Scan(&mentorKinds))
	require.Equal(t, 2, mentorKinds)
}
