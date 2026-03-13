package mixed

import "log/slog"

func example(token string) {
	slog.Info("Starting server!!!")                 // want "lowercase: log message should start with a lowercase letter" "symbols: log message should not contain decorative symbols or emoji"
	slog.Info("user authenticated", "token", token) // want "sensitive: log message may expose sensitive data"
	slog.Info("starting server")
	slog.Info("404 not found")
	slog.Info("token validated")
}
