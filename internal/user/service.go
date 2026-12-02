package user

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

var ErrInvalidEmail = errors.New("email must not be blank")

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) FindByEmail(ctx context.Context, email string) (User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return User{}, ErrInvalidEmail
	}

	u, err := s.repository.FindByEmail(ctx, email)
	if err != nil {
		return User{}, fmt.Errorf("find User: %w", err)
	}

	return u, nil
}
