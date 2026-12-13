// Package domain holds the catalog module's entities, value objects and
// invariants: tracks and their skills, target job roles, the roadmap working
// copy with its lifecycle and publish preconditions, and rubric validation.
// It imports only the standard library and uuid: no database, no HTTP, no
// clock. Every rule here is enforced again by a database constraint, so a
// write that bypasses the domain still cannot store an illegal state.
package domain

// Check is one reason a publish is blocked. Code is a stable machine string the
// API returns to the admin UI; Message is for logs and tests.
type Check struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Checks is the ordered list of failed preconditions.
type Checks []Check

// Codes returns the machine codes of the checks, in order.
func (c Checks) Codes() []string {
	out := make([]string, 0, len(c))
	for _, check := range c {
		out = append(out, check.Code)
	}
	return out
}
