package structured

import (
	"log/slog"

	"go.uber.org/zap"
)

func example(logger *slog.Logger, zapLogger *zap.Logger, sugar *zap.SugaredLogger, password string, token string) {
	logger.Info("user authenticated", "password", password)                // want "sensitive: log message may expose sensitive data"
	slog.Info("request completed", slog.String("token", token))            // want "sensitive: log message may expose sensitive data"
	zapLogger.Info("request completed", zap.String("password", password))  // want "sensitive: log message may expose sensitive data"
	sugar.Infow("request completed", "token", token)                       // want "sensitive: log message may expose sensitive data"
	logger.Info("request completed", "token", "redacted")                  // want "sensitive: log message may expose sensitive data"
	zapLogger.Info("request completed", zap.String("api_key", "redacted")) // want "sensitive: log message may expose sensitive data"
	logger.Info("request completed", "status", "ok")
	zapLogger.Info("request completed", zap.String("status", "ok"))
}
