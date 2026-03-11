package sensitive

import "log/slog"

func example(password string) {
	slog.Info("user password") // want "sensitive: log message may expose sensitive data"
	slog.Info("user authenticated successfully")
	_ = password
}
