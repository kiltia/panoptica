package models

import (
	"time"

	"go.uber.org/zap/zapcore"
)

// Custom wrapper type, which implements [encoding.TextUnmarshaler].
type LogLevelInput struct {
	zapcore.Level
}

// Implement [encoding.TextUnmarshaler] interface.
func (l *LogLevelInput) UnmarshalText(text []byte) error {
	return l.Level.UnmarshalText(text)
}

type LogInput struct {
	Level    LogLevelInput `query:"level"    validate:"required"`
	Duration time.Duration `query:"duration" validate:"required"`
}
