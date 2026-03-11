package lowercase

import (
	"log/slog"

	"go.uber.org/zap"
)

func example(logger *slog.Logger, zapLogger *zap.Logger, sugar *zap.SugaredLogger) {
	slog.Info("Starting server")       // want "lowercase: log message should start with a lowercase letter"
	logger.Error("Failed request")     // want "lowercase: log message should start with a lowercase letter"
	zapLogger.Warn("Warning happened") // want "lowercase: log message should start with a lowercase letter"
	sugar.Infof("Server started")      // want "lowercase: log message should start with a lowercase letter"
	slog.Info("starting server")
	logger.Info("404 not found")
}
