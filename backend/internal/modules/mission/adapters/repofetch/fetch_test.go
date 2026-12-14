package repofetch

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/modules/mission/domain"
)

func TestArchiveURL(t *testing.T) {
	cases := []struct {
		name   string
		repo   string
		sha    string
		want   string
		wantOK bool
	}{
		{"github", "https://github.com/nex/demo", "abc1234", "https://codeload.github.com/nex/demo/tar.gz/abc1234", true},
		{"github with .git", "https://github.com/nex/demo.git", "abc1234", "https://codeload.github.com/nex/demo/tar.gz/abc1234", true},
		{"gitlab", "https://gitlab.com/nex/demo", "ABC1234", "https://gitlab.com/nex/demo/-/archive/abc1234/demo-abc1234.tar.gz", true},
		{"bitbucket", "https://bitbucket.org/nex/demo", "abc1234", "https://bitbucket.org/nex/demo/get/abc1234.tar.gz", true},
		{"unknown host", "https://example.com/nex/demo", "abc1234", "", false},
		{"no repository", "https://github.com/nex", "abc1234", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ArchiveURL(tc.repo, tc.sha)
			if !tc.wantOK {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestArchiveRejectsACommitThatIsNotHex(t *testing.T) {
	_, err := ArchiveURL("https://github.com/nex/demo", "not-a-sha")
	require.ErrorIs(t, err, domain.ErrCommitSHAInvalid)
}

func TestFetchRejectsAHostOutsideTheAllowlist(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("archive"))
	}))
	defer server.Close()

	f := New(Options{AllowPrivateHosts: true})
	_, _, err := f.fetch(context.Background(), server.URL+"/archive")
	require.ErrorIs(t, err, ErrUnknownHost)
}

func TestFetchDownloadsTheArchive(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("archive bytes"))
	}))
	defer server.Close()

	f := New(Options{AllowPrivateHosts: true, TempDir: t.TempDir()})
	f.allowHost = func(string) bool { return true }

	body, size, err := f.fetch(context.Background(), server.URL+"/archive")
	require.NoError(t, err)
	require.Equal(t, int64(len("archive bytes")), size)

	file, ok := body.(*tempFile)
	require.True(t, ok)
	name := file.name
	raw, err := io.ReadAll(body)
	require.NoError(t, err)
	require.Equal(t, "archive bytes", string(raw))
	require.NoError(t, body.Close())
	_, err = os.Stat(name)
	require.True(t, errors.Is(err, os.ErrNotExist), "closing the archive removes the temp file")
}

func TestFetchRejectsAnArchiveOverTheCap(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("x", 100)))
	}))
	defer server.Close()

	f := New(Options{AllowPrivateHosts: true, TempDir: t.TempDir(), MaxBytes: 10})
	f.allowHost = func(string) bool { return true }

	_, _, err := f.fetch(context.Background(), server.URL+"/archive")
	require.ErrorIs(t, err, ErrTooLarge)
}

func TestFetchReportsABadStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	f := New(Options{AllowPrivateHosts: true, TempDir: t.TempDir()})
	f.allowHost = func(string) bool { return true }

	_, _, err := f.fetch(context.Background(), server.URL+"/archive")
	require.Error(t, err)
	require.Contains(t, err.Error(), "status 404")
}
