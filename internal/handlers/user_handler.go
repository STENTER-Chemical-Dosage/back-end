package handlers

import (
	"errors"
	"net/http"

	"back-end/internal/repositories"
	"back-end/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type UserHandler struct {
	userService *services.UserService
	log         *zap.Logger
}

// NewUserHandler wires HTTP handlers to user services.
func NewUserHandler(userService *services.UserService, log *zap.Logger) *UserHandler {
	return &UserHandler{userService: userService, log: log}
}

func (h *UserHandler) GetMe(c *gin.Context) {
	userIDRaw, ok := c.Get("user_id")
	if !ok {
		RespondError(c, h.log, http.StatusUnauthorized, errors.New("missing user id"), "unauthorized")
		return
	}

	userID, err := uuid.Parse(userIDRaw.(string))
	if err != nil {
		RespondError(c, h.log, http.StatusUnauthorized, err, "invalid user id")
		return
	}

	user, err := h.userService.GetByID(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, repositories.ErrUserNotFound) {
			RespondError(c, h.log, http.StatusNotFound, err, "user not found")
			return
		}
		RespondError(c, h.log, http.StatusInternalServerError, err, "failed to load user")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":         user.ID,
		"name":       user.Name,
		"email":      user.Email,
		"role":       user.Role,
		"created_at": user.CreatedAt,
		"updated_at": user.UpdatedAt,
	})
}

func (h *UserHandler) ListAll(c *gin.Context) {
	users, err := h.userService.ListAll(c.Request.Context())
	if err != nil {
		RespondError(c, h.log, http.StatusInternalServerError, err, "failed to list users")
		return
	}

	response := make([]gin.H, 0, len(users))
	for _, user := range users {
		response = append(response, gin.H{
			"id":         user.ID,
			"name":       user.Name,
			"email":      user.Email,
			"role":       user.Role,
			"created_at": user.CreatedAt,
			"updated_at": user.UpdatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{"users": response})
}
