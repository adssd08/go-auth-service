package postgres_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"example.com/auth/internal/user"
	"example.com/auth/internal/user/postgres"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRepository(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("create test pool: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping test database: %v", err)
	}

	repo := postgres.New(pool)
	email := "repo-" + uuid.NewString() + "@example.test"

	const passwordHash = "synthetic-test-hash"

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()

		_, err := pool.Exec(cleanupCtx, `DELETE FROM users WHERE lower(email) = lower($1)`, email)

		if err != nil {
			t.Errorf("clean up test user: %v", err)
		}
	})

	created, err := repo.Create(ctx, user.CreateParams{
		Email:        email,
		PasswordHash: passwordHash,
	})

	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	if created.ID <= 0 {
		t.Errorf("expected positive ID, got %d", created.ID)
	}

	if created.Email != email {
		t.Errorf("email: got %q, want %q", created.Email, email)
	}

	if created.PasswordHash != passwordHash {
		t.Error("stored password hash does not match input")
	}

	if created.CreatedAt.IsZero() {
		t.Error("expected generated creation timestamp")
	}

	found, err := repo.FindByEmail(ctx, strings.ToUpper(email))
	if err != nil {
		t.Fatalf("find user using uppercase email: %v", err)
	}
	if found.ID != created.ID {
		t.Errorf("found ID: got %d, want %d", found.ID, created.ID)
	}

	_, err = repo.Create(ctx, user.CreateParams{
		Email:        strings.ToUpper(email),
		PasswordHash: passwordHash,
	})

	if !errors.Is(err, user.ErrEmailExists) {
		t.Errorf("duplicate email: got %v, want ErrEmailExists", err)
	}

	missingEmail := "missing-" + uuid.NewString() + "@example.test"

	_, err = repo.FindByEmail(ctx, missingEmail)

	if !errors.Is(err, user.ErrNotFound) {
		t.Errorf("missing user: got %v, want ErrNotFound", err)
	}
}
