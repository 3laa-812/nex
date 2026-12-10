package media

import (
	"crypto/sha256"
	"net/url"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestObjectKey(t *testing.T) {
	owner := uuid.MustParse("018f0000-0000-7000-8000-000000000001")
	id := uuid.MustParse("018f0000-0000-7000-8000-0000000000aa")
	now := time.Date(2027, time.March, 9, 23, 30, 0, 0, time.FixedZone("EET", 2*60*60))

	key := ObjectKey(owner, id, now)
	require.Equal(t, "u/018f0000-0000-7000-8000-000000000001/2027/03/018f0000-0000-7000-8000-0000000000aa", key)
	require.True(t, ValidObjectKey(key), "a generated key passes its own check")

	// The month is UTC, so a local midnight on the 1st can belong to the old month.
	require.Contains(t, ObjectKey(owner, id, time.Date(2027, time.March, 1, 0, 30, 0, 0, time.FixedZone("EET", 2*60*60))), "/2027/02/")
}

func TestValidObjectKey(t *testing.T) {
	cases := map[string]bool{
		"u/018f0000-0000-7000-8000-000000000001/2027/03/018f0000-0000-7000-8000-0000000000aa": true,
		"":              false,
		"avatars/a.png": false,
		"u/not-a-uuid/2027/03/018f0000-0000-7000-8000-0000000000aa":                              false,
		"u/018f0000-0000-7000-8000-000000000001/27/03/018f0000-0000-7000-8000-0000000000aa":      false,
		"u/018f0000-0000-7000-8000-000000000001/2027/03/not-a-uuid":                              false,
		"u/018f0000-0000-7000-8000-000000000001/2027/03/018f0000-0000-7000-8000-0000000000aa/..": false,
	}
	for key, want := range cases {
		require.Equal(t, want, ValidObjectKey(key), "key %q", key)
	}
}

func TestUploadValidate(t *testing.T) {
	sum := sha256.Sum256([]byte("hello"))
	ok := Upload{Kind: KindMissionArtifact, ContentType: "application/pdf", SizeBytes: 1024, SHA256: sum[:]}
	require.NoError(t, ok.Validate())

	cases := map[string]Upload{
		"unknown kind":     {Kind: "video", ContentType: "image/png", SizeBytes: 1},
		"empty type":       {Kind: KindAvatar, SizeBytes: 1},
		"type not allowed": {Kind: KindAvatar, ContentType: "image/svg+xml", SizeBytes: 1},
		"zero size":        {Kind: KindAvatar, ContentType: "image/png"},
		"too large":        {Kind: KindAvatar, ContentType: "image/png", SizeBytes: MaxFileSize + 1},
		"short hash":       {Kind: KindAvatar, ContentType: "image/png", SizeBytes: 1, SHA256: []byte{1, 2}},
	}
	for name, in := range cases {
		require.ErrorIs(t, in.Validate(), ErrInvalidUpload, name)
	}

	// The type comparison ignores case and surrounding spaces.
	upper := Upload{Kind: KindAttachment, ContentType: " Text/Plain ", SizeBytes: 10}
	require.NoError(t, upper.Validate())
}

func TestCreateInputValidate(t *testing.T) {
	owner := uuid.MustParse("018f0000-0000-7000-8000-000000000001")
	id := uuid.MustParse("018f0000-0000-7000-8000-0000000000aa")
	key := ObjectKey(owner, id, time.Now())

	good := CreateInput{
		ID: id, OwnerID: owner, Kind: KindAvatar, ObjectKey: key,
		ContentType: "image/png", SizeBytes: 10,
	}
	require.NoError(t, good.Validate())

	missingID := good
	missingID.ID = uuid.Nil
	require.ErrorIs(t, missingID.Validate(), ErrInvalidUpload)

	missingOwner := good
	missingOwner.OwnerID = uuid.Nil
	require.ErrorIs(t, missingOwner.Validate(), ErrInvalidUpload)

	badKey := good
	badKey.ObjectKey = "u/whatever.png"
	require.ErrorIs(t, badKey.Validate(), ErrInvalidUpload)
}

// TestPresignMatchesAWSVector checks the signer against the reference presigned
// URL from the AWS S3 documentation. A mistake in the canonical request, the
// header order or the key derivation changes the signature.
func TestPresignMatchesAWSVector(t *testing.T) {
	s := &Store{ //nolint:gosec // G101: the example key pair from the public AWS documentation
		scheme:    "https",
		host:      "examplebucket.s3.amazonaws.com",
		bucket:    "examplebucket",
		region:    "us-east-1",
		accessKey: "AKIAIOSFODNN7EXAMPLE",
		secretKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
		ttl:       24 * time.Hour,
		now:       func() time.Time { return time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC) },
	}

	raw, expires, err := s.presign("GET", "/test.txt", nil, 24*time.Hour)
	require.NoError(t, err)

	want := "X-Amz-Algorithm=AWS4-HMAC-SHA256" +
		"&X-Amz-Credential=AKIAIOSFODNN7EXAMPLE%2F20130524%2Fus-east-1%2Fs3%2Faws4_request" +
		"&X-Amz-Date=20130524T000000Z" +
		"&X-Amz-Expires=86400" +
		"&X-Amz-SignedHeaders=host" +
		"&X-Amz-Signature=aeeed9bbccd4d02ee5c0109b86d86835f995330da4c265957d157751f604d404"

	require.Equal(t, "https://examplebucket.s3.amazonaws.com/test.txt?"+want, raw)
	require.Equal(t, time.Date(2013, 5, 25, 0, 0, 0, 0, time.UTC), expires.UTC())
}

func TestObjectPathEscapesSegments(t *testing.T) {
	s := &Store{bucket: "nex-uploads"}
	require.Equal(t, "/nex-uploads/u/abc/2027/03/def", s.objectPath("u/abc/2027/03/def"))

	raw, err := url.Parse("http://localhost:8333" + s.objectPath("u/a b/c.png"))
	require.NoError(t, err)
	require.Equal(t, "/nex-uploads/u/a%20b/c.png", raw.EscapedPath())
}

func TestPresignPutSignsContentType(t *testing.T) {
	s := &Store{
		scheme:    "http",
		host:      "localhost:8333",
		bucket:    "nex-uploads",
		region:    "us-east-1",
		accessKey: "any",
		secretKey: "any",
		ttl:       time.Minute,
		now:       time.Now,
	}
	put, err := s.PresignPut("u/abc/2027/03/def", "image/png", 0)
	require.NoError(t, err)
	require.Equal(t, "PUT", put.Method)
	require.Equal(t, "image/png", put.Headers["Content-Type"])
	require.Contains(t, put.URL, "X-Amz-SignedHeaders=content-type%3Bhost")
	require.WithinDuration(t, time.Now().Add(time.Minute), put.ExpiresAt, 5*time.Second)

	_, err = s.PresignPut("", "image/png", 0)
	require.Error(t, err)
	_, err = s.PresignPut("u/abc/2027/03/def", "", 0)
	require.Error(t, err)

	get, err := s.PresignGet("u/abc/2027/03/def", 0)
	require.NoError(t, err)
	require.Equal(t, "GET", get.Method)
	require.Contains(t, get.URL, "X-Amz-SignedHeaders=host")
}

func TestNewStoreValidatesConfig(t *testing.T) {
	base := StoreConfig{
		Endpoint:  "http://localhost:8333",
		Bucket:    "nex-uploads",
		AccessKey: "any",
		SecretKey: "any",
	}
	_, err := NewStore(base)
	require.NoError(t, err)

	cases := map[string]StoreConfig{
		"no endpoint":    {Bucket: "b", AccessKey: "a", SecretKey: "s"},
		"bad scheme":     {Endpoint: "localhost:8333", Bucket: "b", AccessKey: "a", SecretKey: "s"},
		"endpoint path":  {Endpoint: "http://localhost:8333/s3", Bucket: "b", AccessKey: "a", SecretKey: "s"},
		"no bucket":      {Endpoint: "http://localhost:8333", AccessKey: "a", SecretKey: "s"},
		"no secret":      {Endpoint: "http://localhost:8333", Bucket: "b", AccessKey: "a"},
		"ttl too long":   {Endpoint: "http://localhost:8333", Bucket: "b", AccessKey: "a", SecretKey: "s", PresignTTL: 8 * 24 * time.Hour},
		"ttl too short":  {Endpoint: "http://localhost:8333", Bucket: "b", AccessKey: "a", SecretKey: "s", PresignTTL: time.Millisecond},
		"empty endpoint": {},
	}
	for name, cfg := range cases {
		_, err := NewStore(cfg)
		require.Error(t, err, name)
	}
}
