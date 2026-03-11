package symbols

import "log/slog"

func example() {
	slog.Info("server started!!!") // want "symbols: log message should not contain decorative symbols or emoji"
	slog.Info("server started 🚀")  // want "symbols: log message should not contain decorative symbols or emoji"
	slog.Info("server started...") // want "symbols: log message should not contain decorative symbols or emoji"
	slog.Info("server started")
}
