//go:build integration

package testkit

import (
	"context"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/3laa-812/nex/backend/internal/platform/media"
)

// NewS3 starts SeaweedFS 4.57 with its S3 gateway and returns a store for a
// fresh bucket. SeaweedFS replaces MinIO for local S3 (docs/VERSIONS.md).
func NewS3(t *testing.T) *media.Store {
	t.Helper()
	if testing.Short() {
		t.Skip("integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	container, err := testcontainers.Run(ctx, "chrislusf/seaweedfs:4.57",
		testcontainers.WithExposedPorts("8333/tcp"),
		testcontainers.WithCmd("server", "-dir=/data", "-s3", "-s3.port=8333"),
		testcontainers.WithEnv(map[string]string{
			"AWS_ACCESS_KEY_ID":     "nex-test",
			"AWS_SECRET_ACCESS_KEY": "nex-test",
		}),
		testcontainers.WithWaitStrategy(
			wait.ForListeningPort("8333/tcp").WithStartupTimeout(2*time.Minute),
		),
	)
	if err != nil {
		t.Fatalf("seaweedfs: %v", err)
	}
	t.Cleanup(func() {
		if err := testcontainers.TerminateContainer(container); err != nil {
			t.Errorf("terminate seaweedfs: %v", err)
		}
	})

	host, err := container.Host(ctx)
	if err != nil {
		t.Fatalf("seaweedfs host: %v", err)
	}
	port, err := container.MappedPort(ctx, "8333/tcp")
	if err != nil {
		t.Fatalf("seaweedfs port: %v", err)
	}

	store, err := media.NewStore(media.StoreConfig{
		Endpoint:  "http://" + host + ":" + port.Port(),
		Bucket:    "nex-test",
		AccessKey: "nex-test",
		SecretKey: "nex-test",
	})
	if err != nil {
		t.Fatalf("media store: %v", err)
	}
	if err := store.EnsureBucket(ctx); err != nil {
		t.Fatalf("create bucket: %v", err)
	}
	return store
}
