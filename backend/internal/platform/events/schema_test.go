package events

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEventSchemasAreValidJSON(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "events", "schemas")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read schemas: %v", err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name())) //nolint:gosec // names come from the repo's own directory
		if err != nil {
			t.Fatalf("read %s: %v", e.Name(), err)
		}
		var v any
		if err := json.Unmarshal(b, &v); err != nil {
			t.Errorf("invalid JSON schema %s: %v", e.Name(), err)
		}
	}
}

func TestProducedEventsHaveSchemas(t *testing.T) {
	produced := []string{
		"user.registered", "mentor.application.submitted", "mentor.approved", "profile.updated", "user.purge",
		"booking.confirmed", "booking.cancelled", "booking.completed", "booking.no_show", "action_item.created", "action_item.completed",
		"simulation.run.completed", "career_fit.updated", "room.created", "room.session.ended",
		"evidence.added", "skill_confidence.updated", "submission.created", "review.assigned", "review.unassigned",
		"verification.completed", "mission.published", "roadmap.published",
	}
	dir := filepath.Join("..", "..", "..", "events", "schemas")
	for _, typ := range produced {
		name := typ + ".v1.json"
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("missing schema for %s: %v", typ, err)
		}
	}
}
