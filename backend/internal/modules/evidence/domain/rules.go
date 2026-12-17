package domain

import (
	"time"

	"github.com/google/uuid"
)

// The confidence rules (05-domain-rules §8). These are the only places the
// weights, thresholds and decay bands live: changing a value is an edit here
// followed by a replay of all students (the rebuild job); evidence is never
// rewritten.

// KindWeights is the weight each evidence kind contributes.
var KindWeights = map[Kind]float64{
	KindLiveDefense:   4,
	KindCompanyReview: 4,
	KindMentorReview:  3,
	KindPracticalTask: 2,
	KindPeerReview:    1,
}

// Decay bands, in months. An item's decay factor is the band of its age.
const (
	DecayFreshMonths = 12 // up to 12 months: factor 1.0
	DecayMidMonths   = 24 // up to 24 months: factor 0.5; older: factor 0.25
	FreshDecay       = 1.0
	MidDecay         = 0.5
	OldDecay         = 0.25
	ReviewerFloor    = 0.5 // distinct reviewers and effective level count items with decay >= 0.5
	PointsHigh       = 6   // points >= 6 and distinct reviewers >= 2: high
	PointsMedium     = 3   // points >= 3: medium; below: low
	HighReviewersMin = 2
)

// Decay returns the decay factor of an item of the given age.
func Decay(age time.Duration) float64 {
	months := age.Hours() / (30.44 * 24) // average month, matching the doc bands
	switch {
	case months <= DecayFreshMonths:
		return FreshDecay
	case months <= DecayMidMonths:
		return MidDecay
	default:
		return OldDecay
	}
}

// ComputeConfidence is the pure confidence function of 05-domain-rules §8.
// items is one student's evidence for one skill, newest last; superseded
// items (those some other item points at) are excluded. now is injected so
// the function stays testable.
func ComputeConfidence(items []Item, now time.Time) ConfidenceState {
	// Items superseded by a later correction never count.
	superseded := make(map[uuid.UUID]struct{})
	for _, it := range items {
		if it.SupersedesID != nil {
			superseded[*it.SupersedesID] = struct{}{}
		}
	}

	var points float64
	reviewers := make(map[uuid.UUID]struct{})
	var level Level
	seen := false
	onlyPeer := len(items) > 0
	count := 0

	for _, it := range items {
		if _, ok := superseded[it.ID]; ok {
			continue
		}
		count++
		if it.Kind != KindPeerReview {
			onlyPeer = false
		}
		decay := Decay(now.Sub(it.OccurredAt))
		points += KindWeights[it.Kind] * decay
		if decay >= ReviewerFloor {
			if it.ReviewerID != nil {
				reviewers[*it.ReviewerID] = struct{}{}
			}
			if it.Level > level {
				level = it.Level
			}
			seen = true
		}
	}

	// A student with no live evidence keeps the maximum level, one step down.
	if !seen && level == 0 {
		for _, it := range items {
			if _, ok := superseded[it.ID]; ok {
				continue
			}
			if it.Level > level {
				level = it.Level
			}
		}
		if level > LevelMin {
			level--
		}
	} else if level == 0 {
		level = LevelMin
	}

	band := ConfidenceLow
	switch {
	case points >= PointsHigh && len(reviewers) >= HighReviewersMin:
		band = ConfidenceHigh
	case points >= PointsMedium:
		band = ConfidenceMedium
	}
	// Peer-only evidence is capped at low, whatever the numbers say.
	if onlyPeer && count > 0 {
		band = ConfidenceLow
	}

	return ConfidenceState{
		Confidence: band,
		Level:      level,
		Reasons: map[string]any{
			"points":            points,
			"distinctReviewers": len(reviewers),
			"evidenceCount":     count,
			"peerOnly":          onlyPeer && count > 0,
		},
	}
}
