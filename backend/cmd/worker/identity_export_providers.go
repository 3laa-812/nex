package main

import (
	"context"
	"time"

	"github.com/google/uuid"

	identityapp "github.com/3laa-812/nex/backend/internal/modules/identity/app"
	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	learningpg "github.com/3laa-812/nex/backend/internal/modules/learning/adapters/postgres"
	evidencepg "github.com/3laa-812/nex/backend/internal/modules/evidence/adapters/postgres"
	mentoringpg "github.com/3laa-812/nex/backend/internal/modules/mentoring/adapters/postgres"
	simpg "github.com/3laa-812/nex/backend/internal/modules/sim/adapters/postgres"
	notifypg "github.com/3laa-812/nex/backend/internal/modules/notify/adapters/postgres"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

type workerIdentitySigner struct{}

func (workerIdentitySigner) Sign(auth.Principal) (auth.AccessToken, error) {
	return auth.AccessToken{}, nil
}

type workerIdentityProvider struct{}

func (workerIdentityProvider) Verify(context.Context, string) (identityapp.VerifiedIdentity, error) {
	return identityapp.VerifiedIdentity{}, domain.ErrUserNotFound
}

type workerLearningExportProvider struct{ store *learningpg.Store }

func (workerLearningExportProvider) Name() string { return "learning" }

func (p workerLearningExportProvider) Export(ctx context.Context, tx db.Tx, userID uuid.UUID) (any, error) {
	progress, err := p.store.Progress.ListTopicProgressByUser(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"topicProgress": progress}, nil
}

type workerEvidenceExportProvider struct{ store *evidencepg.Store }

func (workerEvidenceExportProvider) Name() string { return "evidence" }

func (p workerEvidenceExportProvider) Export(ctx context.Context, tx db.Tx, userID uuid.UUID) (any, error) {
	items, err := p.store.ListEvidenceByStudent(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	confidence, err := p.store.ListStudentConfidence(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	settings, _ := p.store.GetProfileSettings(ctx, tx, userID)
	return map[string]any{"evidenceItems": items, "skillConfidence": confidence, "profileSettings": settings}, nil
}

type workerMentoringExportProvider struct{ store *mentoringpg.Store }

func (workerMentoringExportProvider) Name() string { return "mentoring" }

func (p workerMentoringExportProvider) Export(ctx context.Context, tx db.Tx, userID uuid.UUID) (any, error) {
	bookings, err := p.store.ListBookingsForUser(ctx, userID, "", time.Time{}, uuid.Nil, false, 100)
	if err != nil {
		return nil, err
	}
	items, err := p.store.ListActionItemsForUser(ctx, userID, "", 100)
	if err != nil {
		return nil, err
	}
	return map[string]any{"bookings": bookings, "actionItems": items}, nil
}

type workerSimExportProvider struct{ store *simpg.Store }

func (workerSimExportProvider) Name() string { return "sim" }

func (p workerSimExportProvider) Export(ctx context.Context, tx db.Tx, userID uuid.UUID) (any, error) {
	runs, err := p.store.ListReflectedRuns(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	fit, ok, err := p.store.GetCareerFit(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"reflectedRuns": runs}
	if ok {
		out["careerFit"] = fit
	}
	return out, nil
}

type workerNotifyExportProvider struct{ store *notifypg.Store }

func (workerNotifyExportProvider) Name() string { return "notify" }

func (p workerNotifyExportProvider) Export(ctx context.Context, tx db.Tx, userID uuid.UUID) (any, error) {
	notifications, err := p.store.ListNotifications(ctx, tx, userID, 0, 100)
	if err != nil {
		return nil, err
	}
	devices, err := p.store.ListDevices(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	prefs, err := p.store.ListPreferences(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"notifications": notifications, "devices": devices, "preferences": prefs}, nil
}

