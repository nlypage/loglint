package falsepositives

import (
	"fmt"
	"log/slog"

	"go.uber.org/zap"
)

func example(logger *slog.Logger, zapLogger *zap.Logger, sugar *zap.SugaredLogger) {
	slog.Info("token validated")
	slog.Info("session established")
	logger.Info("api request completed")
	logger.Info(fmt.Sprintf("status=%d", 200))
	sugar.Infof("request completed in %d ms", 25)
	sugar.Infoln("request completed")
	zapLogger.Info("request completed")
}
