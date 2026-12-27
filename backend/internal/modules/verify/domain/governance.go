package domain

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Domain errors for verification governance (D-32..D-36).
// Formal student appeals are intentionally excluded from MVP (D-37).
var (
	ErrConflictOfInterest      = errors.New("verify: reviewer has a conflict of interest with the submitter")
	ErrOverrideReasonRequired  = errors.New("verify: conflict-of-interest override requires a reason")
	ErrReassignReasonRequired  = errors.New("verify: reviewer reassignment requires a reason")
	ErrAdjudicationReasonReq   = errors.New("verify: admin adjudication requires a final decision reason")
	ErrSecondReviewBlindHidden = errors.New("verify: first review is hidden until the second reviewer submits")
)

// CheckConflict enforces self-review and mentor-relationship conflict prevention (D-34).
// An admin override is permitted only when overrideReason is non-empty.
func CheckConflict(reviewerID, submitterID uuid.UUID, hasMentorRelationship bool, overrideReason string) (overridden bool, err error) {
	hasConflict := reviewerID == submitterID || hasMentorRelationship
	if !hasConflict {
		return false, nil
	}
	if strings.TrimSpace(overrideReason) == "" {
		return false, ErrConflictOfInterest
	}
	return true, nil
}

// ReassignmentRecord preserves immutable reviewer reassignment history (D-33).
type ReassignmentRecord struct {
	SubmissionID   uuid.UUID
	FromReviewerID uuid.UUID
	ToReviewerID   uuid.UUID
	AdminID        uuid.UUID
	Reason         string
	CreatedAt      time.Time
}

// ValidateReassignment validates an admin manual reviewer reassignment (D-33).
func ValidateReassignment(reason string) error {
	if strings.TrimSpace(reason) == "" {
		return ErrReassignReasonRequired
	}
	return nil
}

// CanViewPeerFirstReview enforces blind second independent reviews (D-35).
func CanViewPeerFirstReview(isAdmin bool, viewerHasSubmittedOwnReview bool) bool {
	return isAdmin || viewerHasSubmittedOwnReview
}

// Adjudication captures an admin's final decision on reviewer disagreement (D-36).
type Adjudication struct {
	SubmissionID      uuid.UUID
	AdminID           uuid.UUID
	FinalVerdict      string
	Reason            string
	DeviatedFromFirst bool
	DeviatedFromTwo   bool
	DecidedAt         time.Time
}

// BuildAdjudication validates the reason and records deviations from recommendations (D-36).
func BuildAdjudication(submissionID, adminID uuid.UUID, finalVerdict, firstVerdict, secondVerdict, reason string, now time.Time) (Adjudication, error) {
	trimmed := strings.TrimSpace(reason)
	if trimmed == "" {
		return Adjudication{}, ErrAdjudicationReasonReq
	}
	return Adjudication{
		SubmissionID:      submissionID,
		AdminID:           adminID,
		FinalVerdict:      finalVerdict,
		Reason:            trimmed,
		DeviatedFromFirst: firstVerdict != "" && finalVerdict != firstVerdict,
		DeviatedFromTwo:   secondVerdict != "" && finalVerdict != secondVerdict,
		DecidedAt:         now.UTC(),
	}, nil
}
