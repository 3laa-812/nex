package domain_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
)

func TestParseHandle(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    domain.Handle
		wantErr error
	}{
		{"simple", "alaa", "alaa", nil},
		{"with hyphen", "alaa-812", "alaa-812", nil},
		{"digits", "dev2027", "dev2027", nil},
		{"uppercase is folded", "AlaaDev", "alaadev", nil},
		{"surrounding spaces are trimmed", "  alaa  ", "alaa", nil},
		{"minimum length", "abc", "abc", nil},
		{"maximum length", strings.Repeat("a", 30), domain.Handle(strings.Repeat("a", 30)), nil},
		{"too short", "ab", "", domain.ErrHandleInvalid},
		{"too long", strings.Repeat("a", 31), "", domain.ErrHandleInvalid},
		{"leading hyphen", "-alaa", "", domain.ErrHandleInvalid},
		{"trailing hyphen", "alaa-", "", domain.ErrHandleInvalid},
		{"underscore", "alaa_dev", "", domain.ErrHandleInvalid},
		{"dot", "alaa.dev", "", domain.ErrHandleInvalid},
		{"arabic letters", "علاء", "", domain.ErrHandleInvalid},
		{"space inside", "alaa dev", "", domain.ErrHandleInvalid},
		{"empty", "", "", domain.ErrHandleInvalid},
		{"reserved", "admin", "", domain.ErrHandleReserved},
		{"reserved in caps", "ADMIN", "", domain.ErrHandleReserved},
		{"reserved route", "profiles", "", domain.ErrHandleReserved},
		{"reserved brand", "nex", "", domain.ErrHandleReserved},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := domain.ParseHandle(tc.in)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ParseHandle(%q) error = %v, want %v", tc.in, err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("ParseHandle(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestHandleChangeAllowed(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	handle := func(s string) *domain.Handle {
		h := domain.Handle(s)
		return &h
	}
	at := func(d time.Duration) *time.Time {
		t := now.Add(d)
		return &t
	}

	tests := []struct {
		name      string
		current   *domain.Handle
		changedAt *time.Time
		next      domain.Handle
		wantErr   error
	}{
		{"first handle is always allowed", nil, nil, "alaa", nil},
		{"same handle is a no-op", handle("alaa"), at(-time.Hour), "alaa", nil},
		{"inside the window is locked", handle("alaa"), at(-29 * 24 * time.Hour), "alaadev", domain.ErrHandleLocked},
		{"exactly at the window is allowed", handle("alaa"), at(-domain.HandleChangeWindow), "alaadev", nil},
		{"past the window is allowed", handle("alaa"), at(-31 * 24 * time.Hour), "alaadev", nil},
		{"handle set but no timestamp is allowed", handle("alaa"), nil, "alaadev", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := domain.HandleChangeAllowed(tc.current, tc.changedAt, tc.next, now)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestNewUser(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	u, err := domain.NewUser(uuid.Must(uuid.NewV7()), "alaa@example.com", "  Alaa  ", now)
	if err != nil {
		t.Fatal(err)
	}
	if u.DisplayName != "Alaa" {
		t.Fatalf("display name = %q, want trimmed", u.DisplayName)
	}
	if u.Locale != domain.LocaleArabic {
		t.Fatalf("locale = %q, want ar", u.Locale)
	}
	if u.Timezone != domain.DefaultTimezone {
		t.Fatalf("timezone = %q, want %q", u.Timezone, domain.DefaultTimezone)
	}
	if u.Status != domain.StatusActive {
		t.Fatalf("status = %q, want active", u.Status)
	}
	if !u.CreatedAt.Equal(now) || !u.CreatedAt.Equal(u.UpdatedAt) {
		t.Fatalf("timestamps = %s / %s, want %s", u.CreatedAt, u.UpdatedAt, now)
	}
}

func TestNewUserRejectsBadInput(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	id := uuid.Must(uuid.NewV7())

	if _, err := domain.NewUser(id, "", "Alaa", now); !errors.Is(err, domain.ErrEmailInvalid) {
		t.Fatalf("empty email error = %v", err)
	}
	if _, err := domain.NewUser(id, "alaa@example.com", "   ", now); !errors.Is(err, domain.ErrDisplayNameInvalid) {
		t.Fatalf("blank name error = %v", err)
	}
	if _, err := domain.NewUser(id, "alaa@example.com", strings.Repeat("x", 81), now); !errors.Is(err, domain.ErrDisplayNameInvalid) {
		t.Fatalf("long name error = %v", err)
	}
}

func TestNormalizeEmail(t *testing.T) {
	got, err := domain.NormalizeEmail("  Alaa@Example.COM ")
	if err != nil {
		t.Fatal(err)
	}
	if got != "alaa@example.com" {
		t.Fatalf("got %q", got)
	}
	for _, bad := range []string{"", "alaa", "@example.com", "alaa@", "a b@example.com"} {
		if _, err := domain.NormalizeEmail(bad); !errors.Is(err, domain.ErrEmailInvalid) {
			t.Fatalf("NormalizeEmail(%q) error = %v, want invalid", bad, err)
		}
	}
}

func TestProfileEditApply(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	u, err := domain.NewUser(uuid.Must(uuid.NewV7()), "alaa@example.com", "Alaa", now)
	if err != nil {
		t.Fatal(err)
	}

	got, err := u.Apply(domain.ProfileEdit{DisplayName: " Alaa Mohamed ", Locale: domain.LocaleEnglish})
	if err != nil {
		t.Fatal(err)
	}
	if got.DisplayName != "Alaa Mohamed" || got.Locale != domain.LocaleEnglish {
		t.Fatalf("got %+v", got)
	}
	if got.Timezone != domain.DefaultTimezone {
		t.Fatalf("timezone changed to %q, want unchanged", got.Timezone)
	}
	if u.DisplayName != "Alaa" {
		t.Fatalf("Apply mutated the receiver: %q", u.DisplayName)
	}

	if _, err := u.Apply(domain.ProfileEdit{DisplayName: "Alaa", Locale: "fr"}); !errors.Is(err, domain.ErrLocaleInvalid) {
		t.Fatalf("bad locale error = %v", err)
	}
	if _, err := u.Apply(domain.ProfileEdit{DisplayName: "Alaa", Timezone: "Mars/Olympus"}); !errors.Is(err, domain.ErrTimezoneInvalid) {
		t.Fatalf("bad timezone error = %v", err)
	}
}

func TestValidTimezone(t *testing.T) {
	for _, ok := range []string{"Africa/Cairo", "Asia/Riyadh", "UTC", "Europe/London"} {
		if !domain.ValidTimezone(ok) {
			t.Fatalf("ValidTimezone(%q) = false", ok)
		}
	}
	for _, bad := range []string{"", "Local", "Cairo", "Africa/Cairo2"} {
		if domain.ValidTimezone(bad) {
			t.Fatalf("ValidTimezone(%q) = true", bad)
		}
	}
}

func TestStatusAndRoleValidity(t *testing.T) {
	for _, s := range []domain.Status{domain.StatusActive, domain.StatusSuspended, domain.StatusDeleted} {
		if !s.Valid() {
			t.Fatalf("%q should be valid", s)
		}
	}
	if domain.Status("pending").Valid() {
		t.Fatal("unknown status accepted")
	}
	if !domain.StatusActive.CanSignIn() || domain.StatusSuspended.CanSignIn() || domain.StatusDeleted.CanSignIn() {
		t.Fatal("CanSignIn is wrong")
	}
	for _, r := range []domain.Role{domain.RoleStudent, domain.RoleMentor, domain.RoleReviewer, domain.RoleEmployer, domain.RoleOrgAdmin, domain.RoleAdmin} {
		if !r.Valid() {
			t.Fatalf("%q should be valid", r)
		}
	}
	if domain.Role("owner").Valid() {
		t.Fatal("unknown role accepted")
	}
}
