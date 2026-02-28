package database

import (
	"context"
	"time"

	"back-end/internal/config"
	"back-end/internal/models"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Connect opens the database connection and runs migrations.
// Migration strategy: update models here and re-run the app to auto-migrate.
func Connect(cfg *config.Config, log *zap.Logger) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Error("database connection failed", zap.Error(err))
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Error("database handle failed", zap.Error(err))
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		log.Error("database ping failed", zap.Error(err))
		return nil, err
	}

	if err := db.AutoMigrate(&models.User{}); err != nil {
		log.Error("database migration failed", zap.Error(err))
		return nil, err
	}

	log.Info("database connected")
	return db, nil
}
