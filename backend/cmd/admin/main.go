// Command admin runs guarded administrative CLI operations such as first-admin
// bootstrap (D-01). No public HTTP endpoint exists for bootstrapping admins.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	identitypg "github.com/3laa-812/nex/backend/internal/modules/identity/adapters/postgres"
	identityapp "github.com/3laa-812/nex/backend/internal/modules/identity/app"
	"github.com/3laa-812/nex/backend/internal/platform/clock"
	"github.com/3laa-812/nex/backend/internal/platform/config"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/ids"
	"github.com/3laa-812/nex/backend/internal/platform/obs"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "admin:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 || args[0] != "bootstrap" {
		return fmt.Errorf("usage: admin bootstrap --email <verified-email>")
	}
	fs := flag.NewFlagSet("bootstrap", flag.ContinueOnError)
	email := fs.String("email", "", "email address of the existing verified account to promote to first admin")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if *email == "" {
		return fmt.Errorf("--email is required")
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := obs.NewLogger(cfg.LogLevel, "admin")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := db.Open(ctx, db.Options{
		URL:              cfg.DatabaseURL,
		MaxConns:         2,
		StatementTimeout: 10 * time.Second,
		LockTimeout:      5 * time.Second,
		AppName:          "nex-admin-cli",
	})
	if err != nil {
		return err
	}
	defer pool.Close()

	store := identitypg.New()
	svc, err := identityapp.New(identityapp.Deps{
		Tx:          db.NewRunner(pool),
		Users:       store.Users,
		Roles:       store.Roles,
		Tokens:      store.Tokens,
		Profiles:    store.Profiles,
		Apps:        store.Applications,
		Credentials: store.Credentials,
		Events:      identitypg.NewEventAppender(),
		Audit:       identitypg.NewAuditor(),
		Clock:       clock.System{},
		IDs:         ids.V7{},
		Config:      identityapp.Config{AppURL: cfg.AppURL},
		Log:         log,
	})
	if err != nil {
		return err
	}

	id, err := svc.BootstrapAdmin(ctx, *email)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(os.Stdout, "bootstrapped first admin user_id=%s\n", id)
	return nil
}
