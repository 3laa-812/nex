package postgres

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
)

func uniqueViolation(constraint string) error {
	return &pgconn.PgError{Code: "23505", ConstraintName: constraint}
}

func TestMapUserErrorDistinguishesUniqueConstraints(t *testing.T) {
	if err := mapUserError(uniqueViolation("users_email_key")); !errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("email unique violation mapped to %v, want ErrEmailTaken", err)
	}
	if err := mapUserError(uniqueViolation("users_handle_key")); !errors.Is(err, domain.ErrHandleTaken) {
		t.Fatalf("handle unique violation mapped to %v, want ErrHandleTaken", err)
	}
	err := mapUserError(uniqueViolation("some_other_key"))
	if errors.Is(err, domain.ErrHandleTaken) || errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("unknown unique violation must not report taken: %v", err)
	}
}
