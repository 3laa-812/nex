// Package flags evaluates feature flags from an in-memory snapshot (backend
// design §19, ADR-0013). No flag check makes a network call. Callers depend on
// the Provider interface, so the in-house table can be swapped for a hosted
// service later without touching them.
package flags

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"time"
)

// Kinds from the design. Scripts and the admin API validate against them.
const (
	KindRelease    = "release"
	KindOps        = "ops"
	KindExperiment = "experiment"
)

// BucketCount is the denominator of a rollout. 10000 allows 0.01% steps.
const BucketCount = 10000

// Subject is who a flag is evaluated for. Empty fields simply do not match
// targeting rules that use them.
type Subject struct {
	UserID string
	OrgID  string
	Track  string
	Locale string
	Plan   string
	Roles  []string
}

// Rule is one targeting rule. Every set that is present must match; an empty
// set does not constrain. An empty rule matches nobody. Deny rules win over
// allow rules, wherever they appear in the list.
type Rule struct {
	Allow   bool     `json:"allow"`
	Users   []string `json:"users,omitempty"`
	Roles   []string `json:"roles,omitempty"`
	Orgs    []string `json:"orgs,omitempty"`
	Tracks  []string `json:"tracks,omitempty"`
	Locales []string `json:"locales,omitempty"`
	Plans   []string `json:"plans,omitempty"`
}

// Flag is one row of platform.flags.
type Flag struct {
	Key        string
	Kind       string
	Enabled    bool
	RolloutBPS int
	Rules      []Rule
	Owner      string
	// ExpiresAt is inclusive: the flag still evaluates on that day and stops
	// on the next one.
	ExpiresAt *time.Time
	Version   int
	UpdatedAt time.Time
}

// Validate checks what the database already guards, so a bad row cannot enter
// a snapshot even if a script writes around the constraints.
func (f Flag) Validate() error {
	switch f.Kind {
	case KindRelease, KindOps, KindExperiment:
	default:
		return fmt.Errorf("flags: %q has unknown kind %q", f.Key, f.Kind)
	}
	if f.Key == "" || f.Owner == "" {
		return fmt.Errorf("flags: key and owner are required")
	}
	if f.RolloutBPS < 0 || f.RolloutBPS > BucketCount {
		return fmt.Errorf("flags: %q rollout %d is outside 0..%d", f.Key, f.RolloutBPS, BucketCount)
	}
	return nil
}

// expired reports whether the flag has passed its inclusive expiry date. The
// flag runs until the end of that day (UTC).
func (f Flag) expired(now time.Time) bool {
	return f.ExpiresAt != nil && !now.Before(f.ExpiresAt.AddDate(0, 0, 1))
}

// Evaluate resolves the flag for one subject. def is the safe answer for an
// expired flag; a disabled flag is always off.
func (f Flag) Evaluate(s Subject, now time.Time, def bool) bool {
	if f.expired(now) {
		return def
	}
	if !f.Enabled {
		return false
	}
	// Deny first, so a deny list always wins over any allow rule.
	for _, r := range f.Rules {
		if !r.Allow && r.matches(s) {
			return false
		}
	}
	for _, r := range f.Rules {
		if r.Allow && r.matches(s) {
			return true
		}
	}
	return Bucket(f.Key, s.UserID) < f.RolloutBPS
}

func (r Rule) matches(s Subject) bool {
	if !contains(r.Users, s.UserID) {
		return false
	}
	if len(r.Roles) > 0 && !anyOf(r.Roles, s.Roles) {
		return false
	}
	if !contains(r.Orgs, s.OrgID) || !contains(r.Tracks, s.Track) ||
		!contains(r.Locales, s.Locale) || !contains(r.Plans, s.Plan) {
		return false
	}
	return len(r.Users)+len(r.Roles)+len(r.Orgs)+len(r.Tracks)+len(r.Locales)+len(r.Plans) > 0
}

// contains treats an empty list as unconstrained. A subject with an empty
// attribute matches only an empty list.
func contains(list []string, v string) bool {
	if len(list) == 0 {
		return true
	}
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

func anyOf(list, values []string) bool {
	for _, v := range values {
		for _, item := range list {
			if item == v {
				return true
			}
		}
	}
	return false
}

// Bucket returns a stable 0..9999 position for a subject under one flag. The
// flag key salts the hash, so two flags split their cohorts independently.
// Raising the rollout only adds subjects: it never removes one.
func Bucket(flagKey, subjectID string) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(flagKey + ":" + subjectID))
	return int(h.Sum32() % BucketCount)
}

// ParseRules decodes the jsonb rules column.
func ParseRules(raw []byte) ([]Rule, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var rules []Rule
	if err := json.Unmarshal(raw, &rules); err != nil {
		return nil, fmt.Errorf("flags: rules: %w", err)
	}
	return rules, nil
}
