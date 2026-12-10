package domain_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
)

func TestRefreshTokenUsable(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	base := func() domain.RefreshToken {
		return domain.RefreshToken{
			ID:        uuid.Must(uuid.NewV7()),
			UserID:    uuid.Must(uuid.NewV7()),
			FamilyID:  uuid.Must(uuid.NewV7()),
			TokenHash: []byte("hash"),
			ExpiresAt: now.Add(time.Hour),
			CreatedAt: now.Add(-time.Hour),
		}
	}

	tests := []struct {
		name    string
		mutate  func(*domain.RefreshToken)
		wantErr error
	}{
		{"fresh token", func(*domain.RefreshToken) {}, nil},
		{"expired", func(t *domain.RefreshToken) { t.ExpiresAt = now.Add(-time.Second) }, domain.ErrTokenExpired},
		{"expires exactly now", func(t *domain.RefreshToken) { t.ExpiresAt = now }, domain.ErrTokenExpired},
		{"revoked", func(t *domain.RefreshToken) {
			at := now.Add(-time.Minute)
			t.RevokedAt = &at
		}, domain.ErrTokenRevoked},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tok := base()
			tc.mutate(&tok)
			if err := tok.Usable(now); !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestClassifyReuse(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	usedAt := func(d time.Duration) *time.Time {
		at := now.Add(d)
		return &at
	}

	tests := []struct {
		name string
		used *time.Time
		want domain.ReuseVerdict
	}{
		{"used a second ago is a retry", usedAt(-time.Second), domain.ReuseGrace},
		{"used inside the grace window is a retry", usedAt(-domain.RefreshGraceWindow + time.Second), domain.ReuseGrace},
		{"used exactly at the window edge is theft", usedAt(-domain.RefreshGraceWindow), domain.ReuseTheft},
		{"used yesterday is theft", usedAt(-24 * time.Hour), domain.ReuseTheft},
		{"never used is theft by definition", nil, domain.ReuseTheft},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := domain.ClassifyReuse(domain.RefreshToken{UsedAt: tc.used}, now)
			if got != tc.want {
				t.Fatalf("verdict = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRefreshTokenRotation(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	userID := uuid.Must(uuid.NewV7())
	familyID := uuid.Must(uuid.NewV7())
	agent := "Mozilla/5.0"

	current := domain.NewRefreshToken(uuid.Must(uuid.NewV7()), userID, familyID, []byte("hash-1"), now, &agent)

	if !current.ExpiresAt.Equal(now.Add(domain.RefreshTokenTTL)) {
		t.Fatalf("expiry = %s, want %s", current.ExpiresAt, now.Add(domain.RefreshTokenTTL))
	}

	later := now.Add(5 * time.Minute)
	used, next := current.Rotated(uuid.Must(uuid.NewV7()), []byte("hash-2"), later, &agent)

	if used.UsedAt == nil || !used.UsedAt.Equal(later) {
		t.Fatalf("replaced token used at = %v, want %s", used.UsedAt, later)
	}
	if next.FamilyID != familyID {
		t.Fatalf("family = %s, want the same family %s", next.FamilyID, familyID)
	}
	if next.UserID != userID {
		t.Fatalf("user = %s, want %s", next.UserID, userID)
	}
	if string(next.TokenHash) != "hash-2" {
		t.Fatalf("hash = %q", next.TokenHash)
	}
	if !next.ExpiresAt.Equal(later.Add(domain.RefreshTokenTTL)) {
		t.Fatalf("successor expiry = %s, want the window to slide", next.ExpiresAt)
	}
	if current.UsedAt != nil {
		t.Fatal("Rotated mutated the receiver")
	}
}

func TestRefreshTokenRevoked(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	tok := domain.NewRefreshToken(uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()),
		uuid.Must(uuid.NewV7()), []byte("hash"), now, nil)

	revoked := tok.Revoked(now)
	if revoked.RevokedAt == nil || !revoked.RevokedAt.Equal(now) {
		t.Fatalf("revoked at = %v", revoked.RevokedAt)
	}
	if tok.RevokedAt != nil {
		t.Fatal("Revoked mutated the receiver")
	}
	if err := revoked.Usable(now); !errors.Is(err, domain.ErrTokenRevoked) {
		t.Fatalf("error = %v, want revoked", err)
	}
}
