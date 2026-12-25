package media

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"
)

// ObjectReader opens a stored object for scanning.
type ObjectReader interface {
	Get(ctx context.Context, key string) (io.ReadCloser, error)
}

// ClamAVScanner sends an object to a ClamAV daemon over INSTREAM.
type ClamAVScanner struct {
	source   ObjectReader
	addr     string
	dial     func(ctx context.Context, network, addr string) (net.Conn, error)
	maxBytes int64
}

// NewClamAVScanner builds a scanner over source.
func NewClamAVScanner(source ObjectReader, addr string) *ClamAVScanner {
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	return &ClamAVScanner{
		source:   source,
		addr:     addr,
		dial:     dialer.DialContext,
		maxBytes: 100 << 20,
	}
}

// Scan implements Scanner. A virus is ErrRejected; transport errors are
// returned so the job retries.
func (s *ClamAVScanner) Scan(ctx context.Context, key string) error {
	body, err := s.source.Get(ctx, key)
	if err != nil {
		return fmt.Errorf("media: open %s for scan: %w", key, err)
	}
	defer func() { _ = body.Close() }()

	conn, err := s.dial(ctx, "tcp", s.addr)
	if err != nil {
		return fmt.Errorf("media: connect to clamav: %w", err)
	}
	defer func() { _ = conn.Close() }()
	deadline := time.Now().Add(2 * time.Minute)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	if err := conn.SetDeadline(deadline); err != nil {
		return fmt.Errorf("media: set clamav deadline: %w", err)
	}

	// INSTREAM sends the bytes as they are; zINSTREAM would expect zlib.
	if _, err := conn.Write([]byte("INSTREAM\x00")); err != nil {
		return fmt.Errorf("media: scan command: %w", err)
	}
	if err := streamChunks(conn, body, s.maxBytes); err != nil {
		return fmt.Errorf("media: send %s to clamav: %w", key, err)
	}

	reply, err := bufio.NewReader(conn).ReadString(0)
	if err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("media: read clamav reply: %w", err)
	}
	reply = strings.TrimSpace(strings.TrimRight(reply, "\x00"))
	switch {
	case strings.HasSuffix(reply, " OK"):
		return nil
	case strings.Contains(reply, " FOUND"):
		return fmt.Errorf("%w: %s", ErrRejected, reply)
	default:
		return fmt.Errorf("media: clamav reply %q", reply)
	}
}

func streamChunks(dst io.Writer, src io.Reader, maxBytes int64) error {
	buf := make([]byte, 32*1024)
	var size [4]byte
	var total int64
	for {
		n, err := src.Read(buf)
		if n > 0 {
			total += int64(n)
			if maxBytes > 0 && total > maxBytes {
				return fmt.Errorf("media: object exceeds maximum scan size of %d bytes", maxBytes)
			}
			binary.BigEndian.PutUint32(size[:], uint32(n)) //nolint:gosec // n is at most the 32 KiB buffer
			if _, werr := dst.Write(size[:]); werr != nil {
				return werr
			}
			if _, werr := dst.Write(buf[:n]); werr != nil {
				return werr
			}
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
	}
	_, err := dst.Write([]byte{0, 0, 0, 0})
	return err
}
