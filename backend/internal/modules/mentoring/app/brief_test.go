package app

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/mentoring/domain"
)

// briefRepo embeds Repository so only the methods used by the brief code need
// a body.
type briefRepo struct {
	Repository
	booking     domain.Booking
	actionItems []domain.ActionItem
	last        *domain.BriefLastSession
	stored      []byte
	setCalls    int
}

func (r *briefRepo) GetBooking(context.Context, uuid.UUID) (domain.Booking, error) {
	return r.booking, nil
}

func (r *briefRepo) ListActionItemsForUser(_ context.Context, _ uuid.UUID, state string, limit int) ([]domain.ActionItem, error) {
	if state != "open" {
		return nil, nil
	}
	if len(r.actionItems) > limit {
		return r.actionItems[:limit], nil
	}
	return r.actionItems, nil
}

func (r *briefRepo) LastSessionSummary(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (*domain.BriefLastSession, error) {
	return r.last, nil
}

func (r *briefRepo) GetBookingBrief(context.Context, uuid.UUID) ([]byte, error) {
	return r.stored, nil
}

func (r *briefRepo) SetBookingBrief(_ context.Context, _ uuid.UUID, brief []byte) error {
	r.setCalls++
	r.stored = brief
	return nil
}

type fakeLearningBrief struct {
	progress    []domain.BriefProgressItem
	notes       []domain.BriefTopicNote
	gap         *domain.BriefGap
	progressErr error
}

func (f fakeLearningBrief) Progress(context.Context, uuid.UUID) ([]domain.BriefProgressItem, []domain.BriefTopicNote, error) {
	if f.progressErr != nil {
		return nil, nil, f.progressErr
	}
	return f.progress, f.notes, nil
}

func (f fakeLearningBrief) LatestGap(context.Context, uuid.UUID) (*domain.BriefGap, error) {
	return f.gap, nil
}

type fakeSimBrief struct{ sim *domain.BriefSimulation }

func (f fakeSimBrief) RecentSimulation(context.Context, uuid.UUID) (*domain.BriefSimulation, error) {
	return f.sim, nil
}

type fakeCatalogBrief struct {
	roadmaps map[uuid.UUID]string
	roles    map[uuid.UUID]string
}

func (f fakeCatalogBrief) RoadmapTitle(_ context.Context, id uuid.UUID) (string, error) {
	return f.roadmaps[id], nil
}

func (f fakeCatalogBrief) RoleTitle(_ context.Context, id uuid.UUID) (string, error) {
	return f.roles[id], nil
}

func TestGetBriefBuildsAndStoresTheSnapshot(t *testing.T) {
	now := time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC)
	bookingID, mentorID, studentID := uuid.New(), uuid.New(), uuid.New()
	roadmapID, topicID := uuid.New(), uuid.New()
	roleID, simID, prevBookingID := uuid.New(), uuid.New(), uuid.New()
	topic := "choose a track"

	progress := make([]domain.BriefProgressItem, 0, 12)
	for i := 0; i < 12; i++ {
		progress = append(progress, domain.BriefProgressItem{
			RoadmapID: roadmapID,
			TopicID:   topicID,
			Status:    "in_progress",
			UpdatedAt: now.Add(time.Duration(i) * time.Minute),
		})
	}
	notes := make([]domain.BriefTopicNote, 0, 4)
	for i := 0; i < 4; i++ {
		notes = append(notes, domain.BriefTopicNote{
			RoadmapID: roadmapID,
			TopicID:   topicID,
			Note:      "note",
			UpdatedAt: now.Add(time.Duration(i) * time.Minute),
		})
	}
	repo := &briefRepo{
		booking: domain.Booking{
			ID:        bookingID,
			MentorID:  mentorID,
			StudentID: studentID,
			Topic:     &topic,
			Intake:    json.RawMessage(`{"goal":"learn go","level":"junior"}`),
		},
		actionItems: []domain.ActionItem{
			{ID: uuid.New(), BookingID: bookingID, Title: "do thing", State: domain.ActionItemOpen},
			{ID: uuid.New(), BookingID: bookingID, Title: "do more", State: domain.ActionItemOpen},
		},
		last: &domain.BriefLastSession{BookingID: prevBookingID, Summary: "previous", EndedAt: now},
	}
	svc := NewService(repo, nil, nil, nil, nil)
	svc.SetBriefSources(BriefSources{
		Learning: fakeLearningBrief{
			progress: progress,
			notes:    notes,
			gap: &domain.BriefGap{
				RoleID: roleID,
				Items:  []domain.BriefGapItem{{SkillID: uuid.New(), RequiredLevel: 3, CurrentLevel: 1, Gap: 2}},
			},
		},
		Sim:     fakeSimBrief{sim: &domain.BriefSimulation{SimulationID: simID, Score: 7, CompletedAt: now}},
		Catalog: fakeCatalogBrief{roadmaps: map[uuid.UUID]string{roadmapID: "Backend"}, roles: map[uuid.UUID]string{roleID: "Backend Developer"}},
	})

	br, err := svc.GetBrief(context.Background(), mentorID, bookingID, false)
	if err != nil {
		t.Fatalf("GetBrief: %v", err)
	}
	if br.Goal != "learn go" {
		t.Fatalf("goal = %q, want intake goal", br.Goal)
	}
	if len(br.Intake) == 0 {
		t.Fatal("expected intake to be copied")
	}
	if len(br.RoadmapProgress) != briefProgressLimit {
		t.Fatalf("progress = %d, want %d", len(br.RoadmapProgress), briefProgressLimit)
	}
	if !br.RoadmapProgress[0].UpdatedAt.Equal(now.Add(11 * time.Minute)) {
		t.Fatalf("progress not sorted newest first: %v", br.RoadmapProgress[0].UpdatedAt)
	}
	if br.RoadmapProgress[0].RoadmapTitle != "Backend" {
		t.Fatalf("roadmap title = %q", br.RoadmapProgress[0].RoadmapTitle)
	}
	if len(br.TopicNotes) != briefNotesLimit {
		t.Fatalf("notes = %d, want %d", len(br.TopicNotes), briefNotesLimit)
	}
	if !br.TopicNotes[0].UpdatedAt.Equal(now.Add(3 * time.Minute)) {
		t.Fatalf("notes not sorted newest first")
	}
	if br.TopicNotes[0].RoadmapTitle != "Backend" {
		t.Fatalf("note roadmap title = %q", br.TopicNotes[0].RoadmapTitle)
	}
	if len(br.OpenActionItems) != 2 {
		t.Fatalf("action items = %d, want 2", len(br.OpenActionItems))
	}
	if br.LatestGap == nil || br.LatestGap.RoleTitle != "Backend Developer" {
		t.Fatalf("unexpected gap: %+v", br.LatestGap)
	}
	if br.LastSession == nil || br.LastSession.BookingID != prevBookingID {
		t.Fatalf("unexpected last session: %+v", br.LastSession)
	}
	if br.RecentSimulation == nil || br.RecentSimulation.SimulationID != simID {
		t.Fatalf("unexpected simulation: %+v", br.RecentSimulation)
	}
	if repo.setCalls != 1 || len(repo.stored) == 0 {
		t.Fatalf("brief not stored: calls=%d len=%d", repo.setCalls, len(repo.stored))
	}
}

func TestGetBriefRejectsNonMentor(t *testing.T) {
	bookingID, mentorID, studentID := uuid.New(), uuid.New(), uuid.New()
	repo := &briefRepo{booking: domain.Booking{ID: bookingID, MentorID: mentorID, StudentID: studentID}}
	svc := NewService(repo, nil, nil, nil, nil)

	_, err := svc.GetBrief(context.Background(), studentID, bookingID, false)
	if !errors.Is(err, domain.ErrNotParticipant) {
		t.Fatalf("err = %v, want ErrNotParticipant", err)
	}
	if repo.setCalls != 0 {
		t.Fatalf("student read must not store a brief")
	}
}

func TestGetBriefReturnsStoredSnapshot(t *testing.T) {
	bookingID, mentorID := uuid.New(), uuid.New()
	stored, err := json.Marshal(domain.Brief{
		BookingID:   bookingID,
		Goal:        "stored goal",
		GeneratedAt: time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	repo := &briefRepo{
		booking: domain.Booking{ID: bookingID, MentorID: mentorID},
		stored:  stored,
	}
	svc := NewService(repo, nil, nil, nil, nil)

	br, err := svc.GetBrief(context.Background(), mentorID, bookingID, false)
	if err != nil {
		t.Fatalf("GetBrief: %v", err)
	}
	if br.Goal != "stored goal" {
		t.Fatalf("goal = %q", br.Goal)
	}
	if repo.setCalls != 0 {
		t.Fatalf("stored brief must not be rebuilt")
	}
}

func TestGetBriefToleratesAFailingSource(t *testing.T) {
	bookingID, mentorID := uuid.New(), uuid.New()
	repo := &briefRepo{booking: domain.Booking{ID: bookingID, MentorID: mentorID}}
	svc := NewService(repo, nil, nil, nil, nil)
	svc.SetBriefSources(BriefSources{
		Learning: fakeLearningBrief{
			progressErr: errors.New("learning down"),
			gap:         &domain.BriefGap{RoleID: uuid.New(), Items: []domain.BriefGapItem{}},
		},
	})

	br, err := svc.GetBrief(context.Background(), mentorID, bookingID, false)
	if err != nil {
		t.Fatalf("GetBrief: %v", err)
	}
	if len(br.RoadmapProgress) != 0 || br.LatestGap == nil {
		t.Fatalf("unexpected brief: %+v", br)
	}
}
