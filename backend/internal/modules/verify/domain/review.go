package domain

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// Verdict is the server-computed review result.
type Verdict string

// Review verdicts.
const (
	VerdictVerified      Verdict = "verified"
	VerdictNeedsRevision Verdict = "needs_revision"
)

// Valid reports whether v is a known verdict.
func (v Verdict) Valid() bool {
	return v == VerdictVerified || v == VerdictNeedsRevision
}

// ReviewScore is one criterion score submitted by a reviewer.
type ReviewScore struct {
	CriterionKey string `json:"criterionKey"`
	Score        int    `json:"score"`
}

// ReviewInput is the review request after transport decoding.
type ReviewInput struct {
	RubricID uuid.UUID
	Scores   []ReviewScore
	Verdict  Verdict
	Feedback *string
}

// Review is one immutable verify.reviews row.
type Review struct {
	ID           uuid.UUID
	SubmissionID uuid.UUID
	AssignmentID uuid.UUID
	ReviewerID   uuid.UUID
	ReviewerKind ReviewerKind
	RubricID     uuid.UUID
	Scores       []ReviewScore
	Verdict      Verdict
	Feedback     *string
	CreatedAt    time.Time
}

// RubricLevel is one score description of a rubric criterion.
type RubricLevel struct {
	Score       int
	Description map[string]string
}

// RubricCriterion is the review-facing part of a rubric criterion.
type RubricCriterion struct {
	Key     string
	Label   map[string]string
	SkillID uuid.UUID
	Weight  int
	Levels  []RubricLevel
}

// Rubric is the review-facing rubric shape.
type Rubric struct {
	ID       uuid.UUID
	Slug     string
	Version  int
	Title    map[string]string
	Status   string
	Criteria []RubricCriterion
}

// ReviewContext is the submission, mission and contributor facts the review
// transaction needs.
type ReviewContext struct {
	SubmissionID uuid.UUID
	MissionID    uuid.UUID
	MissionTitle string
	StudentID    uuid.UUID
	TeamID       *uuid.UUID
	Attempt      int
	State        string
	Summary      *string
	RepoURL      *string
	CommitSHA    *string
	SnapshotKey  *string
	SubmittedAt  *time.Time
	RubricID     uuid.UUID
	Difficulty   int
	SkillIDs     []uuid.UUID
	Contributors []uuid.UUID
}

// Review errors.
var (
	ErrSubmissionNotFound = errors.New("verify: submission not found")
	ErrRubricNotFound     = errors.New("verify: rubric not found")
	ErrRubricMismatch     = errors.New("verify: rubric does not match the mission")
	ErrRubricNotPublished = errors.New("verify: rubric is not published")
	ErrInvalidScores      = errors.New("verify: scores must cover every rubric criterion once with 0 to 3")
	ErrVerdictInvalid     = errors.New("verify: verdict is not allowed")
	ErrVerdictMismatch    = errors.New("verify: verdict does not match the computed result")
	ErrFeedbackRequired   = errors.New("verify: feedback is required for needs_revision")
	ErrFeedbackTooLong    = errors.New("verify: feedback is over 4000 characters")
	ErrNotAssigned        = errors.New("verify: reviewer is not assigned to this submission")
	ErrAlreadyReviewed    = errors.New("verify: this reviewer already reviewed the submission")
	ErrInvalidReviewState = errors.New("verify: the submission is not in review")
)

// MaxFeedbackLength is the feedback cap in characters.
const MaxFeedbackLength = 4000

// PeerReviewCount is how many distinct peers a peer review needs.
const PeerReviewCount = 2

// PeerReviewsAgree reports the common verdict when at least two peer reviews
// exist and they all agree.
func PeerReviewsAgree(reviews []Review) (Verdict, bool) {
	if len(reviews) < PeerReviewCount {
		return "", false
	}
	verdict := reviews[0].Verdict
	for _, r := range reviews[1:] {
		if r.Verdict != verdict {
			return "", false
		}
	}
	return verdict, true
}

// PeerReviewsDisagree reports whether the peer reviews disagree about the
// verdict and a mentor review must be requested.
func PeerReviewsDisagree(reviews []Review) bool {
	if len(reviews) < PeerReviewCount {
		return false
	}
	_, agreed := PeerReviewsAgree(reviews)
	return !agreed
}

// ValidateReview checks rubric coverage and scores, computes the verdict and
// returns the scores sorted by criterion key (canonical order).
func ValidateReview(rubric Rubric, in ReviewInput) (Verdict, []ReviewScore, error) {
	if !in.Verdict.Valid() {
		return "", nil, ErrVerdictInvalid
	}
	if len(rubric.Criteria) == 0 || len(in.Scores) != len(rubric.Criteria) {
		return "", nil, ErrInvalidScores
	}
	byKey := make(map[string]RubricCriterion, len(rubric.Criteria))
	for _, c := range rubric.Criteria {
		if c.Weight <= 0 || c.Key == "" {
			return "", nil, ErrInvalidScores
		}
		byKey[c.Key] = c
	}
	normalized := make([]ReviewScore, 0, len(in.Scores))
	seen := make(map[string]struct{}, len(in.Scores))
	for _, s := range in.Scores {
		if _, ok := byKey[s.CriterionKey]; !ok {
			return "", nil, ErrInvalidScores
		}
		if _, dup := seen[s.CriterionKey]; dup {
			return "", nil, ErrInvalidScores
		}
		if s.Score < 0 || s.Score > 3 {
			return "", nil, ErrInvalidScores
		}
		seen[s.CriterionKey] = struct{}{}
		normalized = append(normalized, s)
	}
	if len(seen) != len(byKey) {
		return "", nil, ErrInvalidScores
	}
	sort.Slice(normalized, func(i, j int) bool {
		return normalized[i].CriterionKey < normalized[j].CriterionKey
	})

	computed := VerdictVerified
	var totalWeight, weighted float64
	for _, s := range normalized {
		c := byKey[s.CriterionKey]
		totalWeight += float64(c.Weight)
		weighted += float64(s.Score) * float64(c.Weight)
		if c.Weight >= 4 && s.Score == 0 {
			computed = VerdictNeedsRevision
		}
	}
	if totalWeight == 0 {
		return "", nil, ErrInvalidScores
	}
	if weighted/totalWeight < 2.0 {
		computed = VerdictNeedsRevision
	}
	if in.Verdict != computed {
		return "", nil, ErrVerdictMismatch
	}
	if computed == VerdictNeedsRevision {
		if in.Feedback == nil || strings.TrimSpace(*in.Feedback) == "" {
			return "", nil, ErrFeedbackRequired
		}
	}
	if in.Feedback != nil && utf8.RuneCountInString(*in.Feedback) > MaxFeedbackLength {
		return "", nil, ErrFeedbackTooLong
	}
	return computed, normalized, nil
}

// SkillScores groups normalized scores by rubric skill and returns each
// skill's weighted average.
func SkillScores(rubric Rubric, scores []ReviewScore) map[uuid.UUID]float64 {
	byKey := make(map[string]RubricCriterion, len(rubric.Criteria))
	skills := make(map[uuid.UUID]bool)
	for _, c := range rubric.Criteria {
		byKey[c.Key] = c
		skills[c.SkillID] = true
	}
	type acc struct{ weighted, weight float64 }
	accs := make(map[uuid.UUID]acc, len(skills))
	for _, s := range scores {
		c, ok := byKey[s.CriterionKey]
		if !ok {
			continue
		}
		a := accs[c.SkillID]
		a.weight += float64(c.Weight)
		a.weighted += float64(s.Score) * float64(c.Weight)
		accs[c.SkillID] = a
	}
	out := make(map[uuid.UUID]float64, len(accs))
	for skill, a := range accs {
		if a.weight > 0 {
			out[skill] = a.weighted / a.weight
		}
	}
	return out
}

// EvidenceLevel maps a skill weighted average to the evidence level table in
// 05-domain-rules §7. Averages below 2.0 produce no evidence.
func EvidenceLevel(avg float64) (int, bool) {
	switch {
	case avg < 2.0:
		return 0, false
	case avg < 2.4:
		return 1, true
	case avg < 2.7:
		return 2, true
	case avg < 2.9:
		return 3, true
	default:
		return 4, true
	}
}

// CapLevel caps an evidence level by mission difficulty: difficulty 1 gives
// at most level 2, difficulty 2 at most level 3, difficulty 3 at most 4.
func CapLevel(level, difficulty int) int {
	capLevel := 4
	switch difficulty {
	case 1:
		capLevel = 2
	case 2:
		capLevel = 3
	}
	if level > capLevel {
		return capLevel
	}
	if level < 1 {
		return 1
	}
	return level
}

// EvidenceKind maps the reviewer kind to the evidence ledger kind.
func EvidenceKind(kind ReviewerKind) string {
	switch kind {
	case KindPeer:
		return "peer_review"
	case KindCompany:
		return "company_review"
	default:
		return "mentor_review"
	}
}

// CanonicalReview renders the canonical review payload used for content_hash.
// The caller's evidence module hashes these bytes.
func CanonicalReview(r Review, snapshotKey *string) []byte {
	feedback := ""
	if r.Feedback != nil {
		feedback = strings.TrimSpace(*r.Feedback)
	}
	scores := append([]ReviewScore(nil), r.Scores...)
	sort.Slice(scores, func(i, j int) bool { return scores[i].CriterionKey < scores[j].CriterionKey })
	var b strings.Builder
	fmt.Fprintf(&b, "reviewId=%s\nsubmissionId=%s\nreviewerId=%s\nrubricId=%s\nverdict=%s\nfeedback=%s\n",
		r.ID, r.SubmissionID, r.ReviewerID, r.RubricID, r.Verdict, feedback)
	if snapshotKey != nil {
		fmt.Fprintf(&b, "snapshotKey=%s\n", *snapshotKey)
	}
	for _, s := range scores {
		fmt.Fprintf(&b, "score:%s=%d\n", s.CriterionKey, s.Score)
	}
	return []byte(b.String())
}
