package logger
import("log/slog";"os")
func New(level string)*slog.Logger{l:=slog.LevelInfo;switch level{case "debug":l=slog.LevelDebug;case "warn":l=slog.LevelWarn;case "error":l=slog.LevelError};return slog.New(slog.NewJSONHandler(os.Stdout,&slog.HandlerOptions{Level:l}))}
