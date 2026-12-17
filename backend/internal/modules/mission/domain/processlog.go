package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ProcessLogKind is a mission.process_log.kind value.
type ProcessLogKind string

// The kinds the check constraint allows.
const (
	ProcessLogDecision ProcessLogKind = "decision"
	ProcessLogAttempt  ProcessLogKind = "attempt"
	ProcessLogBlocker  ProcessLogKind = "blocker"
	ProcessLogNote     ProcessLogKind = "note"
	ProcessLogTradeoff ProcessLogKind = "tradeoff"
)

// MaxProcessLogText caps one entry body (a design constant; the API contract
// declares the same limit).
const MaxProcessLogText = 4000

// ProcessLogBody is the JSON body of one entry.
type ProcessLogBody struct {
	Text string `json:"text"`
}

// ProcessLogEntry is one append-only process-log row.
type ProcessLogEntry struct {
	ID           uuid.UUID
	SubmissionID uuid.UUID
	AuthorID     uuid.UUID
	ClientID     uuid.UUID
	Kind         ProcessLogKind
	Body         ProcessLogBody
	CreatedAt    time.Time
}

// ProcessLogInput is one append request.
type ProcessLogInput struct {
	SubmissionID uuid.UUID
	AuthorID     uuid.UUID
	ClientID     uuid.UUID
	Kind         ProcessLogKind
	Text         string
}

// Process-log rule errors.
var (
	ErrProcessLogKindInvalid = errors.New("mission: process log kind is invalid")
	ErrProcessLogTextInvalid = errors.New("mission: process log body is invalid")
	ErrProcessLogClosed      = errors.New("mission: the process log is closed")
)

// ValidProcessLogKind reports whether k is one of the allowed kinds.
func ValidProcessLogKind(k ProcessLogKind) bool {
	switch k {
	case ProcessLogDecision, ProcessLogAttempt, ProcessLogBlocker, ProcessLogNote, ProcessLogTradeoff:
		return true
	}
	return false
}

// ValidateProcessLog checks the request against the process-log rules that
// need no I/O (05-domain-rules §6).
func ValidateProcessLog(in ProcessLogInput) error {
	if in.ClientID == uuid.Nil {
		return fmt.Errorf("%w: clientId is required", ErrProcessLogTextInvalid)
	}
	if !ValidProcessLogKind(in.Kind) {
		return fmt.Errorf("%w: %q", ErrProcessLogKindInvalid, in.Kind)
	}
	text := strings.TrimSpace(in.Text)
	if text == "" || len(text) > MaxProcessLogText {
		return fmt.Errorf("%w: text must have 1 to %d characters", ErrProcessLogTextInvalid, MaxProcessLogText)
	}
	return nil
}

// LogOpen reports whether entries may still be written: allowed from
// enrollment until the submission is verified.
func (s Submission) LogOpen() error {
	if s.State == SubmissionVerified {
		return fmt.Errorf("%w: the submission is verified", ErrProcessLogClosed)
	}
	return nil
}

// EncodeProcessLogBody serialises a validated entry body.
func EncodeProcessLogBody(text string) (json.RawMessage, error) {
	raw, err := json.Marshal(ProcessLogBody{Text: strings.TrimSpace(text)})
	if err != nil {
		return nil, err
	}
	return raw, nil
}
