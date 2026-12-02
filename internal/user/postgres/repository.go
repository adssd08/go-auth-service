package postgres

import (
	"context"
	"errors"
	"fmt"

	"example.com/auth/internal/user"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

var _ user.Repository = (*Repository)(nil)

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, params user.CreateParams) (user.User, error) {
	const query = `
		INSERT INTO users (email,password_hash)
		VALUES ($1, $2)
		RETURNING id, email, password_hash, created_at
	`

	var u user.User

	err := r.pool.QueryRow(
		ctx,
		query,
		params.Email,
		params.PasswordHash,
	).Scan(
		&u.ID,
		&u.Email,
		&u.PasswordHash,
		&u.CreatedAt,
	)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_unique" {
			return user.User{}, user.ErrEmailExists
		}

		return user.User{}, fmt.Errorf("create user: %w", err)
	}

	return u, nil
}

func (r *Repository) FindByEmail(ctx context.Context, email string) (user.User, error) {
	const query = `
		SELECT id, email, password_hash, created_at
		FROM users
		WHERE lower(email) = lower($1)
	`

	var u user.User

	err := r.pool.QueryRow(
		ctx,
		query,
		email,
	).Scan(
		&u.ID,
		&u.Email,
		&u.PasswordHash,
		&u.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return user.User{}, user.ErrNotFound
		}

		return user.User{}, fmt.Errorf("find user by email: %w", err)
	}

	return u, nil
}
