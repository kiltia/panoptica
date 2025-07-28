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

type DurationInput struct {
	time.Duration
}

func (d *DurationInput) UnmarshalText(text []byte) error {
	var err error
	d.Duration, err = time.ParseDuration(string(text))
	if err != nil {
		return err
	}
	return nil
}

type LogInput struct {
	Level    LogLevelInput `query:"level"    validate:"required"`
	Duration DurationInput `query:"duration" validate:"required"`
}
