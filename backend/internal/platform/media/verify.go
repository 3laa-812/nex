package media

import (
	"context"
	"fmt"
	"net/http"
	"strings"
)

// PrefixReader reads the first bytes of an object.
type PrefixReader interface {
	ReadPrefix(ctx context.Context, key string, n int) ([]byte, error)
}

// SniffVerifier checks the declared content type against the real bytes. It is
// the type check that runs before a row becomes available.
type SniffVerifier struct {
	reader PrefixReader
}

// NewSniffVerifier builds a verifier over reader.
func NewSniffVerifier(reader PrefixReader) *SniffVerifier {
	return &SniffVerifier{reader: reader}
}

// Verify implements Verifier.
func (v *SniffVerifier) Verify(ctx context.Context, o Object, _ ObjectInfo) error {
	prefix, err := v.reader.ReadPrefix(ctx, o.ObjectKey, 512)
	if err != nil {
		return err
	}
	detected := mediaType(http.DetectContentType(prefix))
	declared := mediaType(o.ContentType)
	if !sameType(declared, detected) {
		return fmt.Errorf("%w: declared %q but detected %q", ErrRejected, declared, detected)
	}
	return nil
}

func sameType(declared, detected string) bool {
	if declared == detected {
		return true
	}
	// Text formats and JSON have no magic bytes; Go reports them as text.
	return detected == "text/plain" && (strings.HasPrefix(declared, "text/") || declared == "application/json")
}

// mediaType drops the parameters and case from a content type.
func mediaType(contentType string) string {
	base, _, _ := strings.Cut(contentType, ";")
	return strings.ToLower(strings.TrimSpace(base))
}
