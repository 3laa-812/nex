//go:build integration

package testkit

import (
	"context"
	"testing"
	"time"
)

func TestPostgresPing(t *testing.T) {
	pool := NewPostgres(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}
}
