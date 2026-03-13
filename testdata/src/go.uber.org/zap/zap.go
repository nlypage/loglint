package zap

type Logger struct{}

func (l *Logger) Debug(string, ...Field)  {}
func (l *Logger) Info(string, ...Field)   {}
func (l *Logger) Warn(string, ...Field)   {}
func (l *Logger) Error(string, ...Field)  {}
func (l *Logger) DPanic(string, ...Field) {}
func (l *Logger) Panic(string, ...Field)  {}
func (l *Logger) Fatal(string, ...Field)  {}

type SugaredLogger struct{}

func (l *SugaredLogger) Debug(args ...any)                       {}
func (l *SugaredLogger) Info(args ...any)                        {}
func (l *SugaredLogger) Warn(args ...any)                        {}
func (l *SugaredLogger) Error(args ...any)                       {}
func (l *SugaredLogger) Debugw(msg string, keysAndValues ...any) {}
func (l *SugaredLogger) Infow(msg string, keysAndValues ...any)  {}
func (l *SugaredLogger) Warnw(msg string, keysAndValues ...any)  {}
func (l *SugaredLogger) Errorw(msg string, keysAndValues ...any) {}
func (l *SugaredLogger) Debugln(args ...any)                     {}
func (l *SugaredLogger) Infoln(args ...any)                      {}
func (l *SugaredLogger) Warnln(args ...any)                      {}
func (l *SugaredLogger) Errorln(args ...any)                     {}
func (l *SugaredLogger) Debugf(template string, args ...any)     {}
func (l *SugaredLogger) Infof(template string, args ...any)      {}
func (l *SugaredLogger) Warnf(template string, args ...any)      {}
func (l *SugaredLogger) Errorf(template string, args ...any)     {}

type Field struct{}

func String(key string, val string) Field { return Field{} }
func Any(key string, val any) Field       { return Field{} }
