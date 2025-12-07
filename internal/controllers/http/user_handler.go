package http

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/lever-dev/padel-backend/internal/entities"
	"github.com/lever-dev/padel-backend/pkg/httputil"
	"github.com/rs/zerolog/log"
)

type UserService interface {
	GetByID(ctx context.Context, userID string) (*entities.User, error)
	GetByPhoneNumber(ctx context.Context, phoneNumber string) (*entities.User, error)
	GetByNickname(ctx context.Context, nickname string) (*entities.User, error)
	UpdateLastLogin(ctx context.Context, userID string) error
	ListUsers(ctx context.Context) ([]entities.User, error)
}

type UserHandler struct {
	userService UserService
}

func NewUserHandler(service UserService) *UserHandler {
	return &UserHandler{
		userService: service,
	}
}

// UserResponse represents a user in API responses
// swagger:model UserResponse
type UserResponse struct {
	ID          string  `json:"id"                    example:"user-123"`
	Nickname    string  `json:"nickname"              example:"johnny"`
	PhoneNumber string  `json:"phoneNumber"           example:"+77010000000"`
	FirstName   string  `json:"firstName"             example:"John"`
	LastName    string  `json:"lastName"              example:"Doe"`
	CreatedAt   string  `json:"createdAt"             example:"2025-11-01T10:00:00Z"`
	LastLoginAt *string `json:"lastLoginAt,omitempty" example:"2025-11-02T14:30:00Z"`
}

// ListUsersResponse represents the response for listing users
// swagger:model ListUsersResponse
type ListUsersResponse struct {
	Users []UserResponse `json:"users"`
}

// swagger:model UpdateLastLoginRequest
type UpdateLastLoginRequest struct {
}

// GetUser godoc
// @Summary Get a user by ID
// @Description Retrieves a user by their unique ID
// @Tags users
// @Security BearerAuth
// @Param userID path string true "User ID"
// @Produce json
// @Success 200 {object} UserResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404
// @Failure 500
// @Router /v1/users/{userID} [get]
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userID")
	if userID == "" {
		httputil.JSON(w, http.StatusBadRequest, ErrorResponse{Message: "userID is required"})
		return
	}

	user, err := h.userService.GetByID(r.Context(), userID)
	if err != nil {
		if errors.Is(err, entities.ErrNotFound) {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		log.Error().Err(err).Str("userID", userID).Msg("failed to get user")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	resp := mapUserToResponse(user)
	httputil.JSON(w, http.StatusOK, resp)

	log.Info().Str("userID", userID).Msg("successfully retrieved user")
}

// GetUserByPhone godoc
// @Summary Get a user by phone number
// @Description Retrieves a user by their phone number
// @Tags users
// @Security BearerAuth
// @Param phoneNumber query string true "Phone number" example:"+77010000000"
// @Produce json
// @Success 200 {object} UserResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404
// @Failure 500
// @Router /v1/users/by-phone [get]
func (h *UserHandler) GetUserByPhone(w http.ResponseWriter, r *http.Request) {
	phoneNumber := r.URL.Query().Get("phoneNumber")
	if phoneNumber == "" {
		httputil.JSON(w, http.StatusBadRequest, ErrorResponse{
			Message: "phoneNumber query parameter is required",
		})
		return
	}

	user, err := h.userService.GetByPhoneNumber(r.Context(), phoneNumber)
	if err != nil {
		if errors.Is(err, entities.ErrNotFound) {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		log.Error().Err(err).Str("phoneNumber", phoneNumber).Msg("failed to get user by phone")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	resp := mapUserToResponse(user)
	httputil.JSON(w, http.StatusOK, resp)

	log.Info().Str("phoneNumber", phoneNumber).Msg("successfully retrieved user by phone")
}

// GetUserByNickname godoc
// @Summary Get a user by nickname
// @Description Retrieves a user by their nickname
// @Tags users
// @Security BearerAuth
// @Param nickname query string true "Nickname" example:"johnny"
// @Produce json
// @Success 200 {object} UserResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404
// @Failure 500
// @Router /v1/users/by-nickname [get]
func (h *UserHandler) GetUserByNickname(w http.ResponseWriter, r *http.Request) {
	nickname := r.URL.Query().Get("nickname")
	if nickname == "" {
		httputil.JSON(w, http.StatusBadRequest, ErrorResponse{
			Message: "nickname query parameter is required",
		})
		return
	}

	user, err := h.userService.GetByNickname(r.Context(), nickname)
	if err != nil {
		if errors.Is(err, entities.ErrNotFound) {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		log.Error().Err(err).Str("nickname", nickname).Msg("failed to get user by nickname")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	resp := mapUserToResponse(user)
	httputil.JSON(w, http.StatusOK, resp)

	log.Info().Str("nickname", nickname).Msg("successfully retrieved user by nickname")
}

// ListUsers godoc
// @Summary List all users
// @Description Returns a list of all users in the system
// @Tags users
// @Security BearerAuth
// @Produce json
// @Success 200 {object} ListUsersResponse
// @Failure 500
// @Router /v1/users [get]
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.userService.ListUsers(r.Context())
	if err != nil {
		log.Error().Err(err).Msg("failed to list users")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	responses := make([]UserResponse, 0, len(users))
	for _, u := range users {
		responses = append(responses, mapUserToResponse(&u))
	}

	httputil.JSON(w, http.StatusOK, ListUsersResponse{Users: responses})

	log.Info().Int("count", len(users)).Msg("successfully listed users")
}

// UpdateLastLogin godoc
// @Summary Update user's last login timestamp
// @Description Updates the last login timestamp for a user to the current time
// @Tags users
// @Security BearerAuth
// @Param userID path string true "User ID"
// @Success 200
// @Failure 400 {object} ErrorResponse
// @Failure 404
// @Failure 500
// @Router /v1/users/{userID}/last-login [put]
func (h *UserHandler) UpdateLastLogin(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userID")
	if userID == "" {
		httputil.JSON(w, http.StatusBadRequest, ErrorResponse{Message: "userID is required"})
		return
	}

	if err := h.userService.UpdateLastLogin(r.Context(), userID); err != nil {
		if errors.Is(err, entities.ErrNotFound) {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		log.Error().Err(err).Str("userID", userID).Msg("failed to update last login")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)

	log.Info().Str("userID", userID).Msg("successfully updated last login")
}

func mapUserToResponse(user *entities.User) UserResponse {
	resp := UserResponse{
		ID:          user.ID,
		Nickname:    user.Nickname,
		PhoneNumber: user.PhoneNumber,
		FirstName:   user.FirstName,
		LastName:    user.LastName,
		CreatedAt:   user.CreatedAt.UTC().Format(time.RFC3339),
	}

	if user.LastLoginAt != nil {
		lastLogin := user.LastLoginAt.UTC().Format(time.RFC3339)
		resp.LastLoginAt = &lastLogin
	}

	return resp
}
