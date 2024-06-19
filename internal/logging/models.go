package logging

import (
	"fmt"

	"go.uber.org/zap/zapcore"
)

type LogObject struct {
	Event       string
	TraceId     string
	Url         string
	Error       error
	ExtraFields []any
}

func (lo LogObject) MarshalLogObject(enc zapcore.ObjectEncoder) error {
	if lo.Event != "" {
		enc.AddString("event", lo.Event)
	}
	if lo.TraceId != "" {
		enc.AddString("trace_id", lo.TraceId)
	}
	if lo.Url != "" {
		enc.AddString("url", lo.Url)
	}
	if lo.Error != nil {
		enc.AddString("error", lo.Error.Error())
		enc.AddString("error_type", fmt.Sprintf("%T", lo.Error))
	}
	for i := 0; i < len(lo.ExtraFields)-1; i = i + 2 {
		err := enc.AddReflected(lo.ExtraFields[i].(string), lo.ExtraFields[i+1])
		if err != nil {
			return err
		}
	}
	return nil
}

func (lo LogObject) WithExtraFields(extraFields ...interface{}) LogObject {
	lo.ExtraFields = extraFields
	return lo
}
