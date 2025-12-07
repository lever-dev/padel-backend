package user

import (
	"context"
	"fmt"
	"time"

	"github.com/lever-dev/padel-backend/internal/entities"
)

type Service struct {
	userRepo UsersRepository
}

func NewService(repo UsersRepository) *Service {
	return &Service{
		userRepo: repo,
	}
}

func (s *Service) Create(ctx context.Context, user *entities.User) error {
	if err := s.userRepo.Create(ctx, user); err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

func (s *Service) GetByID(ctx context.Context, userID string) (*entities.User, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get by id: %w", err)
	}
	return user, nil
}

func (s *Service) GetByPhoneNumber(ctx context.Context, phoneNumber string) (*entities.User, error) {
	user, err := s.userRepo.GetByPhoneNumber(ctx, phoneNumber)
	if err != nil {
		return nil, fmt.Errorf("get by phone number: %w", err)
	}
	return user, nil
}
func (s *Service) GetByNickname(ctx context.Context, nickname string) (*entities.User, error) {
	u, err := s.userRepo.GetByNickname(ctx, nickname)
	if err != nil {
		return nil, fmt.Errorf("get by nickname: %w", err)
	}
	return &u, nil
}
func (s *Service) UpdateLastLogin(ctx context.Context, userID string) error {
	now := time.Now().UTC()
	if err := s.userRepo.UpdateLastLogin(ctx, userID, now); err != nil {
		return fmt.Errorf("update last login: %w", err)
	}
	return nil
}

func (s *Service) ListUsers(ctx context.Context) ([]entities.User, error) {
	users, err := s.userRepo.ListUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}

	return users, nil
}
