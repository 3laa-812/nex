package domain

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

func testRubric() Rubric {
	skillA, skillB := uuid.New(), uuid.New()
	return Rubric{
		ID:     uuid.New(),
		Status: "published",
		Criteria: []RubricCriterion{
			{Key: "design", SkillID: skillA, Weight: 4},
			{Key: "tests", SkillID: skillA, Weight: 2},
			{Key: "docs", SkillID: skillB, Weight: 2},
		},
	}
}

func TestValidateReviewComputesVerdict(t *testing.T) {
	rubric := testRubric()
	feedback := "needs work"
	cases := []struct {
		name    string
		scores  []ReviewScore
		verdict Verdict
		want    Verdict
		wantErr error
	}{
		{
			name:    "verified average",
			scores:  []ReviewScore{{"design", 2}, {"tests", 2}, {"docs", 2}},
			verdict: VerdictVerified,
			want:    VerdictVerified,
		},
		{
			name:    "low average needs revision",
			scores:  []ReviewScore{{"design", 1}, {"tests", 2}, {"docs", 2}},
			verdict: VerdictNeedsRevision,
			want:    VerdictNeedsRevision,
		},
		{
			name:    "heavy criterion zero needs revision",
			scores:  []ReviewScore{{"design", 0}, {"tests", 3}, {"docs", 3}},
			verdict: VerdictNeedsRevision,
			want:    VerdictNeedsRevision,
		},
		{
			name:    "reviewer verdict must match",
			scores:  []ReviewScore{{"design", 1}, {"tests", 2}, {"docs", 2}},
			verdict: VerdictVerified,
			wantErr: ErrVerdictMismatch,
		},
		{
			name:    "missing criterion",
			scores:  []ReviewScore{{"design", 2}, {"tests", 2}},
			verdict: VerdictVerified,
			wantErr: ErrInvalidScores,
		},
		{
			name:    "duplicate criterion",
			scores:  []ReviewScore{{"design", 2}, {"design", 2}, {"docs", 2}},
			verdict: VerdictVerified,
			wantErr: ErrInvalidScores,
		},
		{
			name:    "score out of range",
			scores:  []ReviewScore{{"design", 4}, {"tests", 2}, {"docs", 2}},
			verdict: VerdictVerified,
			wantErr: ErrInvalidScores,
		},
		{
			name:    "unknown criterion",
			scores:  []ReviewScore{{"design", 2}, {"tests", 2}, {"other", 2}},
			verdict: VerdictVerified,
			wantErr: ErrInvalidScores,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := ReviewInput{RubricID: rubric.ID, Scores: tc.scores, Verdict: tc.verdict}
			if tc.want == VerdictNeedsRevision {
				in.Feedback = &feedback
			}
			got, scores, err := ValidateReview(rubric, in)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("verdict = %s, want %s", got, tc.want)
			}
			if len(scores) != len(rubric.Criteria) {
				t.Fatalf("scores = %v", scores)
			}
		})
	}
}

func TestValidateReviewRequiresFeedbackForNeedsRevision(t *testing.T) {
	rubric := testRubric()
	_, _, err := ValidateReview(rubric, ReviewInput{
		RubricID: rubric.ID,
		Scores:   []ReviewScore{{"design", 1}, {"tests", 1}, {"docs", 1}},
		Verdict:  VerdictNeedsRevision,
	})
	if !errors.Is(err, ErrFeedbackRequired) {
		t.Fatalf("err = %v, want ErrFeedbackRequired", err)
	}
}

func TestEvidenceLevelAndDifficultyCap(t *testing.T) {
	cases := []struct {
		avg   float64
		level int
		ok    bool
	}{
		{1.99, 0, false},
		{2.0, 1, true},
		{2.39, 1, true},
		{2.4, 2, true},
		{2.69, 2, true},
		{2.7, 3, true},
		{2.89, 3, true},
		{2.9, 4, true},
		{3.0, 4, true},
	}
	for _, tc := range cases {
		got, ok := EvidenceLevel(tc.avg)
		if ok != tc.ok || got != tc.level {
			t.Fatalf("EvidenceLevel(%v) = (%d,%v), want (%d,%v)", tc.avg, got, ok, tc.level, tc.ok)
		}
	}
	if got := CapLevel(4, 1); got != 2 {
		t.Fatalf("CapLevel(4,1) = %d, want 2", got)
	}
	if got := CapLevel(4, 2); got != 3 {
		t.Fatalf("CapLevel(4,2) = %d, want 3", got)
	}
	if got := CapLevel(4, 3); got != 4 {
		t.Fatalf("CapLevel(4,3) = %d, want 4", got)
	}
}

func TestSkillScoresAndCanonicalReview(t *testing.T) {
	rubric := testRubric()
	scores := []ReviewScore{{"design", 3}, {"tests", 3}, {"docs", 2}}
	bySkill := SkillScores(rubric, scores)
	if len(bySkill) != 2 {
		t.Fatalf("skills = %v", bySkill)
	}
	for skill, avg := range bySkill {
		if skill == rubric.Criteria[0].SkillID && avg != 3 {
			t.Fatalf("skill A avg = %v, want 3", avg)
		}
		if skill == rubric.Criteria[2].SkillID && avg != 2 {
			t.Fatalf("skill B avg = %v, want 2", avg)
		}
	}
	feedback := " ok "
	r := Review{
		ID: uuid.New(), SubmissionID: uuid.New(), ReviewerID: uuid.New(), RubricID: rubric.ID,
		Scores:  []ReviewScore{{"tests", 3}, {"design", 2}, {"docs", 1}},
		Verdict: VerdictVerified, Feedback: &feedback,
	}
	snap := "snapshots/s/c.tar.gz"
	a := CanonicalReview(r, &snap)
	r.Scores = []ReviewScore{{"docs", 1}, {"tests", 3}, {"design", 2}}
	b := CanonicalReview(r, &snap)
	if string(a) != string(b) {
		t.Fatalf("canonical review depends on score order:\n%s\n%s", a, b)
	}
}

func TestPeerReviewsAgreement(t *testing.T) {
	verified := Review{Verdict: VerdictVerified}
	needs := Review{Verdict: VerdictNeedsRevision}

	if verdict, ok := PeerReviewsAgree([]Review{verified}); ok || verdict != "" {
		t.Fatalf("one review agreed = %q, %v; want pending", verdict, ok)
	}
	if verdict, ok := PeerReviewsAgree([]Review{verified, verified}); !ok || verdict != VerdictVerified {
		t.Fatalf("two verified = %q, %v; want agreed verified", verdict, ok)
	}
	if verdict, ok := PeerReviewsAgree([]Review{needs, needs}); !ok || verdict != VerdictNeedsRevision {
		t.Fatalf("two needs revision = %q, %v; want agreed needs_revision", verdict, ok)
	}
	if _, ok := PeerReviewsAgree([]Review{verified, needs}); ok {
		t.Fatal("disagreeing peers must not agree")
	}
	if !PeerReviewsDisagree([]Review{verified, needs}) {
		t.Fatal("disagreement not detected")
	}
	if PeerReviewsDisagree([]Review{verified, verified}) || PeerReviewsDisagree([]Review{verified}) {
		t.Fatal("agreement or a single review must not be a disagreement")
	}
}
