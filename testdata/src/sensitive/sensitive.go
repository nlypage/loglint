package sensitive

import (
	"fmt"
	"log/slog"

	"go.uber.org/zap"
)

func example(logger *slog.Logger, sugar *zap.SugaredLogger, password string, token string, apiKey string) {
	slog.Info("user password: " + password)        // want "sensitive: log message may expose sensitive data"
	logger.Info(fmt.Sprintf("api_key=%s", apiKey)) // want "sensitive: log message may expose sensitive data"
	sugar.Infof("token: %s", token)                // want "sensitive: log message may expose sensitive data"
	slog.Info("token validated")
	slog.Info("user authenticated successfully")
}
