package english

import "log/slog"

func example() {
	slog.Info("запуск сервера") // want "english: log message should contain English text only"
	slog.Info("starting server")
}
