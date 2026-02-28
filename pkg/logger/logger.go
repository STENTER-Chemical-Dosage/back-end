package logger

import "go.uber.org/zap"

// New returns a production-ready structured logger.
// Always call Sync() before process exit to flush logs.
func New() (*zap.Logger, error) {
	cfg := zap.NewProductionConfig()
	cfg.Encoding = "json"
	cfg.EncoderConfig.TimeKey = "timestamp"
	return cfg.Build()
}
