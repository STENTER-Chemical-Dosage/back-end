package routes

import (
	"back-end/internal/config"
	"back-end/internal/handlers"
	"back-end/internal/middleware"
	"back-end/internal/repositories"
	"back-end/internal/services"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// SetupRouter wires handlers, services, and repositories.
// Handler -> Service -> Repository keeps HTTP concerns, business rules,
// and data access separate and testable.
// Dependency injection flow starts here: create repositories, then services,
// then handlers, then attach handlers to routes.
func SetupRouter(cfg *config.Config, db *gorm.DB, log *zap.Logger) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.RequestLogger(log))

	userRepo := repositories.NewUserRepository(db)
	userService := services.NewUserService(userRepo)
	authService := services.NewAuthService(userRepo, cfg.JWTSecret)

	authHandler := handlers.NewAuthHandler(authService, log)
	userHandler := handlers.NewUserHandler(userService, log)
	healthHandler := handlers.NewHealthHandler(db, log)

	// Public routes
	router.GET("/health", healthHandler.Health)
	router.POST("/auth/register", authHandler.Register)
	router.POST("/auth/login", authHandler.Login)

	// Protected routes: use AuthMiddleware to require a valid JWT.
	protected := router.Group("/")
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret, log))
	protected.GET("/users/me", userHandler.GetMe)

	// Admin-only routes: chain RoleMiddleware to enforce access.
	admin := protected.Group("/admin")
	admin.Use(middleware.RoleMiddleware("admin", log))
	admin.GET("/users", userHandler.ListAll)

	return router
}
