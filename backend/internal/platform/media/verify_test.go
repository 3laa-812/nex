package media

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type fakePrefixReader struct {
	prefix []byte
	err    error
}

func (f fakePrefixReader) ReadPrefix(context.Context, string, int) ([]byte, error) {
	return f.prefix, f.err
}

func TestSniffVerifierAcceptsDeclaredType(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")
	v := NewSniffVerifier(fakePrefixReader{prefix: png})
	require.NoError(t, v.Verify(context.Background(), Object{ContentType: "image/png"}, ObjectInfo{}))
}

func TestSniffVerifierAcceptsTextFormats(t *testing.T) {
	v := NewSniffVerifier(fakePrefixReader{prefix: []byte(`{"ok":true}`)})
	require.NoError(t, v.Verify(context.Background(), Object{ContentType: "application/json"}, ObjectInfo{}))
	require.NoError(t, v.Verify(context.Background(), Object{ContentType: "text/markdown"}, ObjectInfo{}))
}

func TestSniffVerifierRejectsMismatch(t *testing.T) {
	v := NewSniffVerifier(fakePrefixReader{prefix: []byte("plain text")})
	err := v.Verify(context.Background(), Object{ContentType: "image/png"}, ObjectInfo{})
	require.ErrorIs(t, err, ErrRejected)
}

func TestSniffVerifierReturnsReaderError(t *testing.T) {
	readErr := errors.New("storage down")
	v := NewSniffVerifier(fakePrefixReader{err: readErr})
	err := v.Verify(context.Background(), Object{ContentType: "image/png"}, ObjectInfo{})
	require.ErrorIs(t, err, readErr)
}

func TestSniffVerifierDetectsEmptyFileAsText(t *testing.T) {
	v := NewSniffVerifier(fakePrefixReader{prefix: []byte{}})
	require.NoError(t, v.Verify(context.Background(), Object{ContentType: "text/plain"}, ObjectInfo{}))
}
