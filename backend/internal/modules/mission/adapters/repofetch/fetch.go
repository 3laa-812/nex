// Package repofetch downloads the repository of a submission at its commit for
// the mission.snapshot job.
//
// The fetch is SSRF-safe: the archive host comes from the repository
// allowlist, a redirect to any other host is refused, the dialer rejects
// private, loopback and link-local addresses, and the archive size is capped.
package repofetch

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/3laa-812/nex/backend/internal/modules/mission/domain"
)

// MaxArchiveBytes caps one repository archive (design: size caps on anything
// that fetches a URL).
const MaxArchiveBytes int64 = 100 << 20

// ErrTooLarge is returned when the archive passes MaxArchiveBytes.
var ErrTooLarge = errors.New("repofetch: the repository archive is too large")

// ErrUnknownHost is returned when a URL is not on the allowlist.
var ErrUnknownHost = errors.New("repofetch: the host is not allowed")

// archiveHosts are the only hosts this package talks to. GitHub serves archives
// from codeload, GitLab and Bitbucket from their main host.
var archiveHosts = map[string]struct{}{
	"codeload.github.com": {},
	"gitlab.com":          {},
	"bitbucket.org":       {},
}

// namePart is one owner or repository segment.
var namePart = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// Options configures a Fetcher.
type Options struct {
	// Timeout bounds one download. Zero uses five minutes.
	Timeout time.Duration
	// MaxBytes overrides MaxArchiveBytes. Tests use it.
	MaxBytes int64
	// TempDir is where the archive is written. Empty uses the system temp dir.
	TempDir string
	// AllowPrivateHosts turns off the private address guard. Tests only.
	AllowPrivateHosts bool
}

// Fetcher downloads repository archives.
type Fetcher struct {
	client   *http.Client
	maxBytes int64
	tempDir  string
	// allowHost reports whether a host may be reached. Tests replace it.
	allowHost func(host string) bool
}

// New returns a Fetcher.
func New(opts Options) *Fetcher {
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Minute
	}
	maxBytes := opts.MaxBytes
	if maxBytes <= 0 {
		maxBytes = MaxArchiveBytes
	}
	dialer := &net.Dialer{Timeout: 15 * time.Second}
	if !opts.AllowPrivateHosts {
		dialer.Control = rejectPrivateAddresses
	}
	f := &Fetcher{
		maxBytes: maxBytes,
		tempDir:  opts.TempDir,
		allowHost: func(host string) bool {
			_, ok := archiveHosts[strings.ToLower(host)]
			return ok
		},
	}
	f.client = &http.Client{
		Timeout:   timeout,
		Transport: &http.Transport{DialContext: dialer.DialContext},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("repofetch: too many redirects")
			}
			if !f.allowHost(req.URL.Hostname()) {
				return fmt.Errorf("%w: redirect to %s", ErrUnknownHost, req.URL.Host)
			}
			return nil
		},
	}
	return f
}

// Archive downloads the repository at commitSHA and returns the file. The
// caller must close the reader; closing removes the temporary file.
func (f *Fetcher) Archive(ctx context.Context, repoURL, commitSHA string) (io.ReadSeekCloser, int64, error) {
	raw, err := ArchiveURL(repoURL, commitSHA)
	if err != nil {
		return nil, 0, err
	}
	return f.fetch(ctx, raw)
}

// ArchiveURL builds the archive URL of one commit. The repository must be on
// the allowlist of the mission rules.
func ArchiveURL(repoURL, commitSHA string) (string, error) {
	host, err := domain.RepoHost(repoURL)
	if err != nil {
		return "", err
	}
	if err := domain.ValidateCommitSHA(commitSHA); err != nil {
		return "", err
	}
	sha := strings.ToLower(strings.TrimSpace(commitSHA))
	parsed, err := url.Parse(strings.TrimSpace(repoURL))
	if err != nil {
		return "", fmt.Errorf("%w: %s", domain.ErrRepoURLInvalid, err.Error())
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if len(parts) < 2 || !namePart.MatchString(parts[0]) || !namePart.MatchString(strings.TrimSuffix(parts[1], ".git")) {
		return "", fmt.Errorf("%w: %q needs an owner and a repository name", domain.ErrRepoURLInvalid, repoURL)
	}
	owner := parts[0]
	repo := strings.TrimSuffix(parts[1], ".git")

	switch host {
	case "github.com":
		return "https://codeload.github.com/" + owner + "/" + repo + "/tar.gz/" + sha, nil
	case "gitlab.com":
		return "https://gitlab.com/" + owner + "/" + repo + "/-/archive/" + sha + "/" + repo + "-" + sha + ".tar.gz", nil
	case "bitbucket.org":
		return "https://bitbucket.org/" + owner + "/" + repo + "/get/" + sha + ".tar.gz", nil
	default:
		return "", fmt.Errorf("%w: %s", ErrUnknownHost, host)
	}
}

// fetch downloads raw into a temporary file and returns it.
func (f *Fetcher) fetch(ctx context.Context, raw string) (io.ReadSeekCloser, int64, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, 0, fmt.Errorf("repofetch: %w", err)
	}
	if !f.allowHost(u.Hostname()) {
		return nil, 0, fmt.Errorf("%w: %s", ErrUnknownHost, u.Host)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, 0, fmt.Errorf("repofetch: %w", err)
	}
	req.Header.Set("User-Agent", "nex-snapshot")
	resp, err := f.client.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("repofetch: get %s: %w", raw, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, 0, fmt.Errorf("repofetch: get %s: status %d", raw, resp.StatusCode)
	}

	tmp, err := os.CreateTemp(f.tempDir, "nex-snapshot-*")
	if err != nil {
		return nil, 0, fmt.Errorf("repofetch: temp file: %w", err)
	}
	size, err := io.Copy(tmp, io.LimitReader(resp.Body, f.maxBytes+1))
	if err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return nil, 0, fmt.Errorf("repofetch: download %s: %w", raw, err)
	}
	if size > f.maxBytes {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return nil, 0, fmt.Errorf("%w: over %d bytes", ErrTooLarge, f.maxBytes)
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return nil, 0, fmt.Errorf("repofetch: rewind: %w", err)
	}
	return &tempFile{File: tmp, name: tmp.Name()}, size, nil
}

// tempFile removes the archive when the caller closes it.
type tempFile struct {
	*os.File
	name string
}

func (t *tempFile) Close() error {
	err := t.File.Close()
	_ = os.Remove(t.name)
	return err
}

// rejectPrivateAddresses refuses a connection to an address that is not
// public, so a hostname cannot point the worker at the local network.
func rejectPrivateAddresses(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("repofetch: %w", err)
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return fmt.Errorf("repofetch: %q is not an address", host)
	}
	switch {
	case ip.IsLoopback(), ip.IsPrivate(), ip.IsUnspecified(),
		ip.IsLinkLocalUnicast(), ip.IsLinkLocalMulticast(), ip.IsMulticast():
		return fmt.Errorf("repofetch: %s is not a public address", ip)
	default:
		return nil
	}
}
