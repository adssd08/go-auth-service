package user_test

import (
	"context"
	"errors"
	"testing"

	"example.com/auth/internal/user"
)

type fakeRepository struct {
	findByEmail func(context.Context, string) (user.User, error)
}

var _ user.Repository = (*fakeRepository)(nil)

func (f *fakeRepository) Create(ctx context.Context, params user.CreateParams) (user.User, error) {
	panic("unexpected call to Create")
}

func (f *fakeRepository) FindByEmail(ctx context.Context, email string) (user.User, error) {
	return f.findByEmail(ctx, email)
}

func TestServiceFindByEmail(t *testing.T) {
	unavailable := errors.New("storage unavailable")

	tests := []struct {
		name      string
		email     string
		repoError error
		wantError error
		wantCall  bool
	}{
		{
			name:     "normalizes input",
			email:    "  ALICE@Example.Test  ",
			wantCall: true,
		},
		{
			name:      "rejects blank input",
			email:     " \t\n ",
			wantError: user.ErrInvalidEmail,
		},
		{
			name:      "preserves missing user error",
			email:     "alice@example.test",
			repoError: user.ErrNotFound,
			wantError: user.ErrNotFound,
			wantCall:  true,
		},
		{
			name:      "preserves storage failure",
			email:     "alice@example.test",
			repoError: unavailable,
			wantError: unavailable,
			wantCall:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			called := false
			expected := user.User{
				ID:    42,
				Email: "alice@example.test",
			}

			repo := &fakeRepository{
				findByEmail: func(gotCtx context.Context, email string) (user.User, error) {
					called = true

					if gotCtx != ctx {
						t.Error("service did not forward the caller context")
					}
					if email != expected.Email {
						t.Errorf("repository received email %q", email)
					}

					if tt.repoError != nil {
						return user.User{}, tt.repoError
					}

					return expected, nil

				},
			}

			service := user.NewService(repo)

			got, err := service.FindByEmail(ctx, tt.email)
			if !errors.Is(err, tt.wantError) {
				t.Fatalf("got error %v, want %v", err, tt.wantError)
			}
			if called != tt.wantCall {
				t.Errorf("repository called: got %t, want %t", called, tt.wantCall)
			}

			if tt.wantError == nil && got != expected {
				t.Errorf("got user %+v, want %+v", got, expected)
			}

			if tt.wantError != nil && got != (user.User{}) {
				t.Error("expected an empty user on failure")
			}

		})
	}

}
