package sslog

import (
	"log/slog"
	"os"
)

var logger *slog.Logger

func New() *slog.Logger {
	opt := &slog.HandlerOptions{
		AddSource:   true,
		Level:       slog.LevelInfo,
		ReplaceAttr: nil,
	}
	logger = slog.New(slog.NewJSONHandler(os.Stdout, opt)).With("prefix", "sslog")
	slog.SetDefault(logger)
	return logger
}

func OutN(n int) {
	for i := range n {
		logger.Info("sslog outn", "current value is ", i)
	}
}
