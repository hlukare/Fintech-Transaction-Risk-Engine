package logger

import (
	"fmt"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var log *zap.Logger

func Init(logLevel string) error {
	var config zap.Config

	if logLevel == "development" {
		config = zap.NewDevelopmentConfig()
	} else {
		config = zap.NewProductionConfig()
	}

	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	config.OutputPaths = []string{"stdout"}
	config.ErrorOutputPaths = []string{"stderr"}

	var err error
	log, err = config.Build()
	if err != nil {
		return fmt.Errorf("failed to initialize logger: %w", err)
	}

	return nil
}

func Get() *zap.Logger {
	if log == nil {
		// Fallback logger
		log, _ = zap.NewProduction()
	}
	return log
}

func Sugar() *zap.SugaredLogger {
	return Get().Sugar()
}

func Close() error {
	if log != nil {
		return log.Sync()
	}
	return nil
}
