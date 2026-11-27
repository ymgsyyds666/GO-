package
 httplog

import
 (
    "log/slog"
    "time"
)
func LogRequest(logger *slog.Logger, method, path string, cost time.Duration){
	logger.Info(
    "request",
    slog.String("method", method),
    slog.String("path", path),
    slog.Int64("cost_ms", cost.Milliseconds()),
	slog.Any("error", slog.AnyValue()),
)
}
