package wsticket

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type fakeStore struct {
	values map[string]string
	ttl    time.Duration
}

func newFakeStore() *fakeStore { return &fakeStore{values: map[string]string{}} }

func (s *fakeStore) Put(_ context.Context, key, value string, ttl time.Duration) error {
	s.values[key] = value
	s.ttl = ttl
	return nil
}

func (s *fakeStore) Take(_ context.Context, key string) (string, error) {
	v, ok := s.values[key]
	if !ok {
		return "", ErrNotFound
	}
	delete(s.values, key)
	return v, nil
}

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

func TestIssueAndRedeemIsSingleUse(t *testing.T) {
	store := newFakeStore()
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	issuer := NewIssuer(store, fixedClock{now: now})
	userID := uuid.New()

	ticket, err := issuer.Issue(context.Background(), Claim{UserID: userID})
	require.NoError(t, err)
	require.NotEmpty(t, ticket.Value)
	require.Equal(t, TTL, store.ttl)
	require.Equal(t, now.Add(TTL), ticket.ExpiresAt)

	claim, err := issuer.Redeem(context.Background(), ticket.Value)
	require.NoError(t, err)
	require.Equal(t, userID, claim.UserID)
	require.Nil(t, claim.RoomID)

	_, err = issuer.Redeem(context.Background(), ticket.Value)
	require.ErrorIs(t, err, ErrNotFound, "a ticket is good for one connection")
}

func TestTicketsAreDistinct(t *testing.T) {
	issuer := NewIssuer(newFakeStore(), fixedClock{now: time.Now()})
	a, err := issuer.Issue(context.Background(), Claim{UserID: uuid.New()})
	require.NoError(t, err)
	b, err := issuer.Issue(context.Background(), Claim{UserID: uuid.New()})
	require.NoError(t, err)
	require.NotEqual(t, a.Value, b.Value)
}

func TestRedeemExpired(t *testing.T) {
	store := newFakeStore()
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	issuer := NewIssuer(store, fixedClock{now: now})
	ticket, err := issuer.Issue(context.Background(), Claim{UserID: uuid.New()})
	require.NoError(t, err)

	late := NewIssuer(store, fixedClock{now: now.Add(TTL)})
	_, err = late.Redeem(context.Background(), ticket.Value)
	require.ErrorIs(t, err, ErrNotFound)
}

func TestRedeemUnknownAndEmpty(t *testing.T) {
	issuer := NewIssuer(newFakeStore(), fixedClock{now: time.Now()})
	_, err := issuer.Redeem(context.Background(), "not-a-ticket")
	require.ErrorIs(t, err, ErrNotFound)
	_, err = issuer.Redeem(context.Background(), "")
	require.ErrorIs(t, err, ErrNotFound)
}

func TestIssueWithoutStoreFails(t *testing.T) {
	issuer := NewIssuer(nil, fixedClock{now: time.Now()})
	_, err := issuer.Issue(context.Background(), Claim{UserID: uuid.New()})
	require.Error(t, err)
}
