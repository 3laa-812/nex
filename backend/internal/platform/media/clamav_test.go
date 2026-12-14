package media

import (
	"context"
	"encoding/binary"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type fakeObjectReader struct {
	body string
	err  error
}

func (f fakeObjectReader) Get(context.Context, string) (io.ReadCloser, error) {
	if f.err != nil {
		return nil, f.err
	}
	return io.NopCloser(strings.NewReader(f.body)), nil
}

func TestClamAVScanner(t *testing.T) {
	tests := map[string]struct {
		reply   string
		wantErr bool
	}{
		"clean": {reply: "stream: OK\x00"},
		"virus": {reply: "stream: Eicar-Test-Signature FOUND\x00", wantErr: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var lc net.ListenConfig
			ln, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
			require.NoError(t, err)
			defer func() { _ = ln.Close() }()

			done := make(chan error, 1)
			go func() {
				conn, err := ln.Accept()
				if err != nil {
					done <- err
					return
				}
				defer func() { _ = conn.Close() }()
				_ = conn.SetDeadline(time.Now().Add(5 * time.Second))

				cmd := make([]byte, len("INSTREAM\x00"))
				if _, err := io.ReadFull(conn, cmd); err != nil {
					done <- err
					return
				}
				got := 0
				var size [4]byte
				for {
					if _, err := io.ReadFull(conn, size[:]); err != nil {
						done <- err
						return
					}
					n := int(binary.BigEndian.Uint32(size[:]))
					if n == 0 {
						break
					}
					chunk := make([]byte, n)
					if _, err := io.ReadFull(conn, chunk); err != nil {
						done <- err
						return
					}
					got += n
				}
				if got != len("hello") {
					done <- io.ErrUnexpectedEOF
					return
				}
				_, err = conn.Write([]byte(tc.reply))
				done <- err
			}()

			scanner := NewClamAVScanner(fakeObjectReader{body: "hello"}, ln.Addr().String())
			err = scanner.Scan(context.Background(), "u/key")
			require.NoError(t, <-done)
			if tc.wantErr {
				require.ErrorIs(t, err, ErrRejected)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestClamAVScannerReturnsReadError(t *testing.T) {
	readErr := io.ErrUnexpectedEOF
	scanner := NewClamAVScanner(fakeObjectReader{err: readErr}, "127.0.0.1:1")
	require.ErrorIs(t, scanner.Scan(context.Background(), "u/key"), readErr)
}
