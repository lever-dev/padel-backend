package user_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/lever-dev/padel-backend/internal/entities"
	"github.com/lever-dev/padel-backend/internal/services/user"
	"github.com/lever-dev/padel-backend/internal/services/user/mocks"
	"github.com/stretchr/testify/require"
)

func TestService_ListUsers(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	type testCase struct {
		name       string
		setupMocks func(mockRepo *mocks.MockUsersRepository)
		wantErr    bool
		wantCount  int
	}

	tests := []testCase{
		{
			name: "success with multiple users",
			setupMocks: func(mockRepo *mocks.MockUsersRepository) {
				mockRepo.EXPECT().
					ListUsers(ctx).
					Return([]entities.User{
						{
							ID:          "user-1",
							Nickname:    "alice",
							PhoneNumber: "+77010000001",
							FirstName:   "Alice",
							LastName:    "Smith",
							CreatedAt:   time.Now(),
						},
						{
							ID:          "user-2",
							Nickname:    "bob",
							PhoneNumber: "+77010000002",
							FirstName:   "Bob",
							LastName:    "Jones",
							CreatedAt:   time.Now(),
						},
					}, nil)
			},
			wantErr:   false,
			wantCount: 2,
		},
		{
			name: "success with empty list",
			setupMocks: func(mockRepo *mocks.MockUsersRepository) {
				mockRepo.EXPECT().
					ListUsers(ctx).
					Return([]entities.User{}, nil)
			},
			wantErr:   false,
			wantCount: 0,
		},
		{
			name: "repository error",
			setupMocks: func(mockRepo *mocks.MockUsersRepository) {
				mockRepo.EXPECT().
					ListUsers(ctx).
					Return(nil, fmt.Errorf("db error"))
			},
			wantErr:   true,
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := mocks.NewMockUsersRepository(ctrl)
			svc := user.NewService(mockRepo)

			tt.setupMocks(mockRepo)

			users, err := svc.ListUsers(ctx)

			if tt.wantErr {
				require.Error(t, err)
				require.Contains(t, err.Error(), "list users")
				require.Nil(t, users)
			} else {
				require.NoError(t, err)
				require.Len(t, users, tt.wantCount)
			}
		})
	}
}

func TestService_Create(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	sampleUser := &entities.User{
		ID:          "user-1",
		Nickname:    "alice",
		PhoneNumber: "+77010000001",
		FirstName:   "Alice",
		LastName:    "Smith",
		CreatedAt:   time.Now(),
	}

	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := mocks.NewMockUsersRepository(ctrl)
		svc := user.NewService(mockRepo)

		mockRepo.EXPECT().
			Create(ctx, sampleUser).
			Return(nil)

		err := svc.Create(ctx, sampleUser)
		require.NoError(t, err)
	})

	t.Run("repository error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockRepo := mocks.NewMockUsersRepository(ctrl)
		svc := user.NewService(mockRepo)

		mockRepo.EXPECT().
			Create(ctx, sampleUser).
			Return(fmt.Errorf("db error"))

		err := svc.Create(ctx, sampleUser)
		require.Error(t, err)
		require.Contains(t, err.Error(), "create user")
	})
}
