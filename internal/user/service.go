package user

import (
	"context"
	"errors"
)

var ErrInvalidInput = errors.New("invalid input")

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, name string, email string) (User, error) {
	if name == "" || email == "" {
		return User{}, ErrInvalidInput
	}
	u := User{
		Name:  name,
		Email: email,
	}
	return s.repo.Create(ctx, u)
}

func (s *Service) GetByID(ctx context.Context, id int64) (User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, name string, email string) (User, error) {
	if name == "" || email == "" || id <= 0 {
		return User{}, ErrInvalidInput
	}
	u := User{
		ID:    id,
		Name:  name,
		Email: email,
	}
	return s.repo.Update(ctx, u)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidInput
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]User, error) {
	return s.repo.List(ctx)
}
