package log

import (
	"fmt"

	"go.uber.org/zap/zapcore"
)

type L struct {
	Event   LogEvent
	TraceId string
	Url     string
	Error   error
	Extra   []any
}

func (l L) MarshalLogObject(enc zapcore.ObjectEncoder) error {
	if l.Event != "" {
		enc.AddString("event", l.Event.String())
	}
	if l.TraceId != "" {
		enc.AddString("trace_id", l.TraceId)
	}
	if l.Url != "" {
		enc.AddString("url", l.Url)
	}
	if l.Error != nil {
		enc.AddString("error", l.Error.Error())
		enc.AddString("error_type", fmt.Sprintf("%T", l.Error))
	}

	if len(l.Extra) == 0 {
		return nil
	} else if len(l.Extra)%2 == 0 {
		extra := map[string]any{}
		for i := 0; i < len(l.Extra)-1; i = i + 2 {
			if s, ok := l.Extra[i].(string); ok {
				extra[s] = l.Extra[i+1]
			} else {
				S.Errorw(
					"Log Extra contains a key, which isn't a string",
					L{
						Event:   LogEventLogParsing,
						TraceId: l.TraceId,
					},
				)
			}
		}
		if err := enc.AddReflected("extra", extra); err != nil {
			return err
		}
	} else {
		S.Errorw(
			"Log Extra array isn't of even size, ignoring",
			L{
				Event:   LogEventLogParsing,
				TraceId: l.TraceId,
			},
		)
	}
	return nil
}
