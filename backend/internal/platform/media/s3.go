package media

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// ErrNotFound is returned when an object or row does not exist.
var ErrNotFound = errors.New("media: not found")

// ErrStorage is returned when object storage answers with an unexpected status.
var ErrStorage = errors.New("media: storage error")

// SigV4 constants. The client is small on purpose: presigning is about 150
// lines of HMAC, and an SDK would be an unpinned dependency (docs/VERSIONS.md).
const (
	sigAlgorithm    = "AWS4-HMAC-SHA256"
	sigService      = "s3"
	unsignedPayload = "UNSIGNED-PAYLOAD"
	maxPresignTTL   = 7 * 24 * time.Hour
)

// StoreConfig configures an S3-compatible endpoint.
type StoreConfig struct {
	// Endpoint is scheme and host, for example http://localhost:8333.
	Endpoint string
	// Region is part of the signature scope. Any value works with SeaweedFS.
	Region string
	Bucket string
	// AccessKey and SecretKey sign every request. Locally SeaweedFS accepts any.
	AccessKey string
	SecretKey string
	// PresignTTL is the default lifetime of a signed URL.
	PresignTTL time.Duration
}

// Presigned is one signed URL and what the client must send with it.
type Presigned struct {
	URL       string
	Method    string
	Headers   map[string]string
	ExpiresAt time.Time
}

// ObjectInfo is what a HEAD request reports about a stored object.
type ObjectInfo struct {
	Size         int64
	ContentType  string
	ETag         string
	LastModified time.Time
}

// Store talks to one bucket on an S3-compatible service. It is safe for
// concurrent use.
type Store struct {
	scheme    string
	host      string
	bucket    string
	region    string
	accessKey string
	secretKey string
	ttl       time.Duration
	now       func() time.Time
	client    *http.Client
}

// NewStore validates cfg and returns a store.
func NewStore(cfg StoreConfig) (*Store, error) {
	u, err := url.Parse(cfg.Endpoint)
	if err != nil {
		return nil, fmt.Errorf("media: endpoint: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("media: endpoint %q needs an http or https scheme", cfg.Endpoint)
	}
	if u.Host == "" {
		return nil, fmt.Errorf("media: endpoint %q needs a host", cfg.Endpoint)
	}
	if strings.Trim(u.Path, "/") != "" {
		return nil, fmt.Errorf("media: endpoint %q must not have a path", cfg.Endpoint)
	}
	if cfg.Bucket == "" {
		return nil, errors.New("media: bucket is required")
	}
	if cfg.AccessKey == "" || cfg.SecretKey == "" {
		return nil, errors.New("media: access key and secret key are required")
	}
	region := cfg.Region
	if region == "" {
		region = "us-east-1"
	}
	ttl := cfg.PresignTTL
	if ttl == 0 {
		ttl = 5 * time.Minute
	}
	if ttl < time.Second || ttl > maxPresignTTL {
		return nil, fmt.Errorf("media: presign ttl %s must be between 1s and %s", ttl, maxPresignTTL)
	}
	return &Store{
		scheme:    u.Scheme,
		host:      u.Host,
		bucket:    cfg.Bucket,
		region:    region,
		accessKey: cfg.AccessKey,
		secretKey: cfg.SecretKey,
		ttl:       ttl,
		now:       time.Now,
		client:    &http.Client{Timeout: 30 * time.Second},
	}, nil
}

// Bucket is the bucket the store writes to.
func (s *Store) Bucket() string { return s.bucket }

// PresignPut signs an upload for key. The client must send the returned
// content type, because it is part of the signature. A ttl of zero uses the
// store default.
func (s *Store) PresignPut(key, contentType string, ttl time.Duration) (Presigned, error) {
	if strings.TrimSpace(key) == "" {
		return Presigned{}, errors.New("media: key is required")
	}
	if strings.TrimSpace(contentType) == "" {
		return Presigned{}, errors.New("media: content type is required")
	}
	raw, expires, err := s.presign(http.MethodPut, s.objectPath(key), map[string]string{"content-type": contentType}, ttl)
	if err != nil {
		return Presigned{}, err
	}
	return Presigned{
		URL:       raw,
		Method:    http.MethodPut,
		Headers:   map[string]string{"Content-Type": contentType},
		ExpiresAt: expires,
	}, nil
}

// PresignGet signs a download for key. Authorization happens before this call;
// the URL is valid for a few minutes only (design: 5 minutes).
func (s *Store) PresignGet(key string, ttl time.Duration) (Presigned, error) {
	if strings.TrimSpace(key) == "" {
		return Presigned{}, errors.New("media: key is required")
	}
	raw, expires, err := s.presign(http.MethodGet, s.objectPath(key), nil, ttl)
	if err != nil {
		return Presigned{}, err
	}
	return Presigned{URL: raw, Method: http.MethodGet, Headers: nil, ExpiresAt: expires}, nil
}

// Stat reads the object's size and type without downloading it.
func (s *Store) Stat(ctx context.Context, key string) (ObjectInfo, error) {
	resp, err := s.do(ctx, http.MethodHead, s.objectPath(key), nil, nil)
	if err != nil {
		return ObjectInfo{}, err
	}
	defer drain(resp)
	if resp.StatusCode == http.StatusNotFound {
		return ObjectInfo{}, ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return ObjectInfo{}, statusError("stat", key, resp)
	}
	info := ObjectInfo{
		Size:        resp.ContentLength,
		ContentType: resp.Header.Get("Content-Type"),
		ETag:        strings.Trim(resp.Header.Get("ETag"), `"`),
	}
	if lm := resp.Header.Get("Last-Modified"); lm != "" {
		if t, err := http.ParseTime(lm); err == nil {
			info.LastModified = t
		}
	}
	return info, nil
}

// Get opens the object for reading. The caller must close the body. The
// ClamAV scanner streams the body to the daemon.
func (s *Store) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	resp, err := s.do(ctx, http.MethodGet, s.objectPath(key), nil, nil)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusNotFound {
		_ = resp.Body.Close()
		return nil, ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		defer drain(resp)
		return nil, statusError("get", key, resp)
	}
	return resp.Body, nil
}

// ReadPrefix reads up to n bytes from the start of an object. The verifier
// uses it to check the real content type.
func (s *Store) ReadPrefix(ctx context.Context, key string, n int) ([]byte, error) {
	if n < 1 || n > 4096 {
		return nil, fmt.Errorf("media: read prefix size %d must be between 1 and 4096", n)
	}
	resp, err := s.do(ctx, http.MethodGet, s.objectPath(key), map[string]string{
		"range": fmt.Sprintf("bytes=0-%d", n-1),
	}, nil)
	if err != nil {
		return nil, err
	}
	defer drain(resp)
	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrNotFound
	}
	if resp.StatusCode != http.StatusPartialContent && resp.StatusCode != http.StatusOK {
		return nil, statusError("read prefix", key, resp)
	}
	buf := make([]byte, n)
	read, err := io.ReadFull(resp.Body, buf)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return nil, err
	}
	return buf[:read], nil
}

// Put writes an object with one signed request. The body is hashed before it is
// sent, so the caller must pass a seekable reader. It is used by jobs that
// produce an object, such as the repository snapshot.
func (s *Store) Put(ctx context.Context, key, contentType string, body io.ReadSeeker, size int64) error {
	if strings.TrimSpace(key) == "" {
		return errors.New("media: key is required")
	}
	if strings.TrimSpace(contentType) == "" {
		return errors.New("media: content type is required")
	}
	if body == nil {
		return errors.New("media: body is required")
	}
	if size < 0 {
		return errors.New("media: size must not be negative")
	}
	hash := sha256.New()
	if _, err := io.Copy(hash, body); err != nil {
		return fmt.Errorf("media: hash %s: %w", key, err)
	}
	if _, err := body.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("media: rewind %s: %w", key, err)
	}
	resp, err := s.doStream(ctx, http.MethodPut, s.objectPath(key),
		map[string]string{"content-type": contentType}, body, size, hex.EncodeToString(hash.Sum(nil)))
	if err != nil {
		return err
	}
	defer drain(resp)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusNoContent {
		return statusError("put", key, resp)
	}
	return nil
}

// Delete removes an object. A missing object is not an error, so a repeated
// sweep is harmless.
func (s *Store) Delete(ctx context.Context, key string) error {
	resp, err := s.do(ctx, http.MethodDelete, s.objectPath(key), nil, nil)
	if err != nil {
		return err
	}
	defer drain(resp)
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusNoContent || resp.StatusCode == http.StatusOK {
		return nil
	}
	return statusError("delete", key, resp)
}

// EnsureBucket creates the bucket when it does not exist. Production buckets
// are provisioned by hand; local setup and tests use this.
func (s *Store) EnsureBucket(ctx context.Context) error {
	resp, err := s.do(ctx, http.MethodPut, "/"+escapeSegment(s.bucket), nil, nil)
	if err != nil {
		return err
	}
	defer drain(resp)
	switch resp.StatusCode {
	case http.StatusOK, http.StatusNoContent, http.StatusConflict:
		return nil
	default:
		return statusError("create bucket", s.bucket, resp)
	}
}

// objectPath is /{bucket}/{key with each segment escaped}.
func (s *Store) objectPath(key string) string {
	segments := strings.Split(key, "/")
	for i, seg := range segments {
		segments[i] = escapeSegment(seg)
	}
	return "/" + escapeSegment(s.bucket) + "/" + strings.Join(segments, "/")
}

// presign returns a signed URL built with SigV4 query authentication.
func (s *Store) presign(method, path string, headers map[string]string, ttl time.Duration) (string, time.Time, error) {
	if ttl == 0 {
		ttl = s.ttl
	}
	if ttl < time.Second || ttl > maxPresignTTL {
		return "", time.Time{}, fmt.Errorf("media: presign ttl %s must be between 1s and %s", ttl, maxPresignTTL)
	}

	now := s.now().UTC()
	amzDate := now.Format("20060102T150405Z")
	dateStamp := now.Format("20060102")
	scope := dateStamp + "/" + s.region + "/" + sigService + "/aws4_request"

	signed := make(map[string]string, len(headers)+1)
	signed["host"] = s.host
	for k, v := range headers {
		signed[strings.ToLower(k)] = strings.TrimSpace(v)
	}
	names := slices.Sorted(maps.Keys(signed))
	signedHeaders := strings.Join(names, ";")

	query := "X-Amz-Algorithm=" + escapeSegment(sigAlgorithm) +
		"&X-Amz-Credential=" + escapeSegment(s.accessKey+"/"+scope) +
		"&X-Amz-Date=" + amzDate +
		"&X-Amz-Expires=" + strconv.FormatInt(int64(ttl/time.Second), 10) +
		"&X-Amz-SignedHeaders=" + escapeSegment(signedHeaders)

	signature := s.signature(method, path, query, canonicalHeaders(names, signed), signedHeaders, unsignedPayload, amzDate, dateStamp)
	return s.scheme + "://" + s.host + path + "?" + query + "&X-Amz-Signature=" + signature, now.Add(ttl), nil
}

// do sends a request with a small body signed with the Authorization header. It
// is used for HEAD, DELETE and bucket administration, where a URL is not
// shared.
func (s *Store) do(ctx context.Context, method, path string, headers map[string]string, body []byte) (*http.Response, error) {
	return s.doStream(ctx, method, path, headers, bytes.NewReader(body), int64(len(body)), sha256Hex(body))
}

// doStream signs and sends one request over a reader of a known length.
func (s *Store) doStream(ctx context.Context, method, path string, headers map[string]string, body io.Reader, size int64, payloadHash string) (*http.Response, error) {
	src := body
	if src == nil {
		src = http.NoBody
	}
	req, err := http.NewRequestWithContext(ctx, method, s.scheme+"://"+s.host+path, src)
	if err != nil {
		return nil, fmt.Errorf("media: new request: %w", err)
	}

	now := s.now().UTC()
	amzDate := now.Format("20060102T150405Z")
	dateStamp := now.Format("20060102")
	scope := dateStamp + "/" + s.region + "/" + sigService + "/aws4_request"

	signed := make(map[string]string, len(headers)+3)
	signed["host"] = s.host
	signed["x-amz-content-sha256"] = payloadHash
	signed["x-amz-date"] = amzDate
	for k, v := range headers {
		signed[strings.ToLower(k)] = strings.TrimSpace(v)
	}
	names := slices.Sorted(maps.Keys(signed))
	signedHeaders := strings.Join(names, ";")

	sig := s.signature(method, path, "", canonicalHeaders(names, signed), signedHeaders, payloadHash, amzDate, dateStamp)
	req.Header.Set("Authorization", sigAlgorithm+" Credential="+s.accessKey+"/"+scope+
		", SignedHeaders="+signedHeaders+", Signature="+sig)
	req.Header.Set("X-Amz-Date", amzDate)
	req.Header.Set("X-Amz-Content-Sha256", payloadHash)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	// A nil body must not be sent as chunked.
	req.ContentLength = size

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("media: %s %s: %w", method, path, err)
	}
	return resp, nil
}

// signature signs canonicalRequest built from the parts above and returns the
// hex signature. query is the canonical query string, empty for header auth.
func (s *Store) signature(method, path, query, headers, signedHeaders, payloadHash, amzDate, dateStamp string) string {
	canonicalRequest := strings.Join([]string{
		method,
		path,
		query,
		headers,
		signedHeaders,
		payloadHash,
	}, "\n")
	scope := dateStamp + "/" + s.region + "/" + sigService + "/aws4_request"
	stringToSign := strings.Join([]string{
		sigAlgorithm,
		amzDate,
		scope,
		sha256Hex([]byte(canonicalRequest)),
	}, "\n")

	key := hmacSHA256([]byte("AWS4"+s.secretKey), dateStamp)
	key = hmacSHA256(key, s.region)
	key = hmacSHA256(key, sigService)
	key = hmacSHA256(key, "aws4_request")
	return hex.EncodeToString(hmacSHA256(key, stringToSign))
}

func canonicalHeaders(names []string, values map[string]string) string {
	var b strings.Builder
	for _, name := range names {
		b.WriteString(name)
		b.WriteString(":")
		b.WriteString(values[name])
		b.WriteString("\n")
	}
	return b.String()
}

func hmacSHA256(key []byte, data string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(data))
	return mac.Sum(nil)
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// escapeSegment applies RFC 3986 encoding to one path or query segment.
func escapeSegment(s string) string {
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}

func statusError(op, key string, resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	return fmt.Errorf("%w: %s %s: %s: %s", ErrStorage, op, key, resp.Status, strings.TrimSpace(string(body)))
}

func drain(resp *http.Response) {
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
	_ = resp.Body.Close()
}
