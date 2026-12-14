// Package media stores uploads in S3-compatible object storage (SeaweedFS
// locally) and tracks them in platform.media_objects (backend design §14).
//
// Files never pass through the API. The API writes a pending row and returns a
// presigned PUT; a worker job checks the stored object before it marks the row
// available.
package media

import (
	"errors"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Kind is the kind of file, mirroring the media_objects.kind check constraint.
type Kind string

// Kinds the design allows.
const (
	KindAvatar          Kind = "avatar"
	KindMissionArtifact Kind = "mission_artifact"
	KindAttachment      Kind = "attachment"
)

// MaxFileSize is the per-file cap from the design (25 MB).
const MaxFileSize int64 = 25 << 20

// MaxStagedBytes caps the total size of one owner's uploads that are not yet
// part of a submission (design: 100 MB per submission). Until submissions land
// in M6-T4, every pending or available upload of the owner counts as staged.
const MaxStagedBytes int64 = 100 << 20

// allowedTypes is the upload allowlist. A completion check still sniffs the
// real type from magic bytes (M6-T3); this list only rejects obvious mistakes.
var allowedTypes = map[string]struct{}{
	"application/pdf":  {},
	"application/zip":  {},
	"application/json": {},
	"image/gif":        {},
	"image/jpeg":       {},
	"image/png":        {},
	"image/webp":       {},
	"text/csv":         {},
	"text/markdown":    {},
	"text/plain":       {},
}

// ErrInvalidUpload is returned when an upload request breaks a rule.
var ErrInvalidUpload = errors.New("media: invalid upload")

// ErrQuotaExceeded is returned when the owner used the daily upload quota.
var ErrQuotaExceeded = errors.New("media: upload quota exceeded")

// ErrTooLarge is returned when a new upload would pass MaxStagedBytes.
var ErrTooLarge = errors.New("media: staged uploads too large")

// ErrMediaUnavailable is returned when a submission names an upload that is
// not an available, unlinked upload of the caller.
var ErrMediaUnavailable = errors.New("media: upload is not available for a submission")

// Valid reports whether k is a known kind.
func (k Kind) Valid() bool {
	switch k {
	case KindAvatar, KindMissionArtifact, KindAttachment:
		return true
	default:
		return false
	}
}

// ObjectKey returns the storage key for a new upload:
// u/{owner}/{yyyy}/{mm}/{id} (backend design §14).
//
// The date segment spreads objects over prefixes, and the id makes the key
// unique even when one user uploads twice in the same second.
func ObjectKey(ownerID, id uuid.UUID, now time.Time) string {
	utc := now.UTC()
	return fmt.Sprintf("u/%s/%04d/%02d/%s", ownerID, utc.Year(), int(utc.Month()), id)
}

// ValidObjectKey reports whether key has the shape ObjectKey produces. Keys are
// generated server-side, so this only guards against a stored value from a
// manual write.
func ValidObjectKey(key string) bool {
	parts := strings.Split(key, "/")
	if len(parts) != 5 || parts[0] != "u" {
		return false
	}
	if _, err := uuid.Parse(parts[1]); err != nil {
		return false
	}
	if len(parts[2]) != 4 || len(parts[3]) != 2 {
		return false
	}
	if _, err := uuid.Parse(parts[4]); err != nil {
		return false
	}
	// path.Clean drops "." and ".." segments and duplicate slashes.
	return path.Clean(key) == key
}

// Upload is a request to presign a new file.
type Upload struct {
	Kind        Kind
	ContentType string
	SizeBytes   int64
}

// Validate checks the upload against the allowlist and size caps.
func (u Upload) Validate() error {
	switch {
	case !u.Kind.Valid():
		return fmt.Errorf("%w: kind %q is not one of avatar, mission_artifact, attachment", ErrInvalidUpload, u.Kind)
	case u.ContentType == "":
		return fmt.Errorf("%w: content type is required", ErrInvalidUpload)
	case u.SizeBytes < 1:
		return fmt.Errorf("%w: size must be positive", ErrInvalidUpload)
	case u.SizeBytes > MaxFileSize:
		return fmt.Errorf("%w: size %d exceeds the %d byte limit", ErrInvalidUpload, u.SizeBytes, MaxFileSize)
	}
	if _, ok := allowedTypes[strings.ToLower(strings.TrimSpace(u.ContentType))]; !ok {
		return fmt.Errorf("%w: content type %q is not allowed", ErrInvalidUpload, u.ContentType)
	}
	return nil
}
