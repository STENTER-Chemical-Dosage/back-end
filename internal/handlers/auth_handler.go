package handlers

import (
	"errors"
	"net/http"

	"back-end/internal/models"
	"back-end/internal/services"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AuthHandler struct {
	authService *services.AuthService
	log         *zap.Logger
}

// NewAuthHandler wires HTTP handlers to auth services.
func NewAuthHandler(authService *services.AuthService, log *zap.Logger) *AuthHandler {
	return &AuthHandler{authService: authService, log: log}
}

type registerRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondError(c, h.log, http.StatusBadRequest, err, "invalid request payload")
		return
	}

	user := &models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
		Role:     "user",
	}

	token, err := h.authService.Register(c.Request.Context(), user)
	if err != nil {
		if errors.Is(err, services.ErrEmailTaken) {
			RespondError(c, h.log, http.StatusConflict, err, "email already registered")
			return
		}
		RespondError(c, h.log, http.StatusInternalServerError, err, "registration failed")
		return
	}

	c.JSON(http.StatusCreated, gin.H{"token": token})
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondError(c, h.log, http.StatusBadRequest, err, "invalid request payload")
		return
	}

	token, err := h.authService.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) {
			h.log.Warn("authentication failed", zap.String("email", req.Email))
			RespondError(c, h.log, http.StatusUnauthorized, err, "invalid credentials")
			return
		}
		RespondError(c, h.log, http.StatusInternalServerError, err, "login failed")
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}
