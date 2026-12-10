//go:build integration

package media_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/platform/media"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

func TestStoreAgainstSeaweedFS(t *testing.T) {
	store := testkit.NewS3(t)
	ctx := context.Background()
	key := "u/018f0000-0000-7000-8000-000000000001/2027/03/018f0000-0000-7000-8000-0000000000aa"
	body := []byte("hello from the media package")

	put, err := store.PresignPut(key, "text/plain", 2*time.Minute)
	require.NoError(t, err)
	require.Equal(t, http.MethodPut, put.Method)

	req, err := http.NewRequestWithContext(ctx, put.Method, put.URL, strings.NewReader(string(body)))
	require.NoError(t, err)
	for k, v := range put.Headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode, "the presigned PUT is accepted by the gateway")

	// The object exists with the declared size and type.
	info, err := store.Stat(ctx, key)
	require.NoError(t, err)
	require.EqualValues(t, len(body), info.Size)
	require.Equal(t, "text/plain", info.ContentType)

	// A signed GET returns the same bytes.
	get, err := store.PresignGet(key, 2*time.Minute)
	require.NoError(t, err)
	got, err := http.Get(get.URL) // #nosec G107 -- URL comes from our own signer
	require.NoError(t, err)
	defer got.Body.Close()
	require.Equal(t, http.StatusOK, got.StatusCode)
	raw, err := io.ReadAll(got.Body)
	require.NoError(t, err)
	require.Equal(t, body, raw)

	// Delete is idempotent, and the object is gone afterwards.
	require.NoError(t, store.Delete(ctx, key))
	require.NoError(t, store.Delete(ctx, key))
	_, err = store.Stat(ctx, key)
	require.ErrorIs(t, err, media.ErrNotFound)
}

func TestPresignedPutRejectsWrongContentType(t *testing.T) {
	store := testkit.NewS3(t)
	ctx := context.Background()
	key := "u/018f0000-0000-7000-8000-000000000001/2027/03/018f0000-0000-7000-8000-0000000000bb"

	put, err := store.PresignPut(key, "text/plain", time.Minute)
	require.NoError(t, err)

	req, err := http.NewRequestWithContext(ctx, put.Method, put.URL, strings.NewReader("data"))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/zip") // not the signed value
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusForbidden, resp.StatusCode)
}

func TestPresignedURLsExpire(t *testing.T) {
	store := testkit.NewS3(t)
	key := "u/018f0000-0000-7000-8000-000000000001/2027/03/018f0000-0000-7000-8000-0000000000cc"

	put, err := store.PresignPut(key, "text/plain", time.Second)
	require.NoError(t, err)
	require.WithinDuration(t, time.Now().Add(time.Second), put.ExpiresAt, 5*time.Second)

	// An already-expired URL is refused: the signature covers X-Amz-Expires.
	expired, err := store.PresignPut(key, "text/plain", time.Second)
	require.NoError(t, err)
	time.Sleep(2 * time.Second)

	resp, err := http.DefaultClient.Do(mustRequest(t, expired))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusForbidden, resp.StatusCode)
}

func mustRequest(t *testing.T, p media.Presigned) *http.Request {
	t.Helper()
	req, err := http.NewRequest(http.MethodPut, p.URL, strings.NewReader("data"))
	require.NoError(t, err)
	for k, v := range p.Headers {
		req.Header.Set(k, v)
	}
	return req
}
