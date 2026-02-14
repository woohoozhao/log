package logger

import (
	"log/slog"
	"os"
)

type SLogger struct {
	logger *slog.Logger
}

func NewS() *SLogger {
	opt := &slog.HandlerOptions{
		AddSource:   true,
		Level:       slog.LevelInfo,
		ReplaceAttr: nil,
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, opt)).With("prefix", "sslog")

	return &SLogger{logger: logger}
}

func (s *SLogger) OutN(n int) {
	for i := range n {
		s.logger.Info("sslog outn", "current value is ", i)
	}
}
