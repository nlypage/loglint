package config_sensitive

import "log/slog"

func example(refreshToken string) {
	slog.Info("refresh token: " + refreshToken) // want "sensitive: log message may expose sensitive data"
}
