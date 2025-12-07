//go:generate mockgen -source=dependency.go -destination=./mocks/mocks.go -package=mocks

package user

import (
	"context"
	"time"

	"github.com/lever-dev/padel-backend/internal/entities"
)

type UsersRepository interface {
	Create(ctx context.Context, user *entities.User) error
	GetByID(ctx context.Context, userID string) (*entities.User, error)
	GetByPhoneNumber(ctx context.Context, phoneNumber string) (*entities.User, error)
	GetByNickname(ctx context.Context, nickname string) (entities.User, error)
	UpdateLastLogin(ctx context.Context, userID string, lastLogin time.Time) error
	ListUsers(ctx context.Context) ([]entities.User, error)
}
