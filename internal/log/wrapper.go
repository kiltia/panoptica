package log

import "go.uber.org/zap"

/**
* Basically, redefine [zap]'s methods to require an argument
* of the [L] type.
 */

// With adds a variadic number of fields to the logging context. It accepts a
// mix of strongly-typed Field objects and loosely-typed key-value pairs. When
// processing pairs, the first element of the pair is used as the field key
// and the second as the field value.
func (s *Logger) With(args ...any) *Logger {
	return &Logger{
		internal: s.internal.With(args...),
	}
}

// Debugf formats the message according to the format specifier
// and logs it at [zap.DebugLevel].
func (s *Logger) Debugf(template string, args ...any) {
	s.internal.Debugf(template, args...)
}

// Infof formats the message according to the format specifier
// and logs it at [zap.InfoLevel].
func (s *Logger) Infof(template string, args ...any) {
	s.internal.Infof(template, args...)
}

// Warnf formats the message according to the format specifier
// and logs it at [zap.WarnLevel].
func (s *Logger) Warnf(template string, args ...any) {
	s.internal.Warnf(template, args...)
}

// Errorf formats the message according to the format specifier
// and logs it at [zap.ErrorLevel].
func (s *Logger) Errorf(template string, args ...any) {
	s.internal.Errorf(template, args...)
}

// DPanicf formats the message according to the format specifier
// and logs it at [zap.DPanicLevel].
// In development, the logger then panics. (See [zap.DPanicLevel] for details.)
func (s *Logger) DPanicf(template string, args ...any) {
	s.internal.DPanicf(template, args...)
}

// Panicf formats the message according to the format specifier
// and panics.
func (s *Logger) Panicf(template string, args ...any) {
	s.internal.Panicf(template, args...)
}

// Fatalf formats the message according to the format specifier
// and calls os.Exit.
func (s *Logger) Fatalf(template string, args ...any) {
	s.internal.Fatalf(template, args...)
}

// Debugw logs a message with some additional context. The variadic key-value
// pairs are treated as they are in With.
//
// When debug-level logging is disabled, this is much faster than
//
//	s.With(keysAndValues).Debug(msg)
func (s *Logger) Debugw(msg string, logObject L, keysAndValues ...any) {
	args := append([]any{zap.Inline(logObject)}, keysAndValues...)
	s.internal.Debugw(msg, args...)
}

// Infow logs a message with some additional context. The variadic key-value
// pairs are treated as they are in With.
func (s *Logger) Infow(msg string, logObject L, keysAndValues ...any) {
	args := append([]any{zap.Inline(logObject)}, keysAndValues...)
	s.internal.Infow(msg, args...)
}

// Warnw logs a message with some additional context. The variadic key-value
// pairs are treated as they are in With.
func (s *Logger) Warnw(msg string, logObject L, keysAndValues ...any) {
	args := append([]any{zap.Inline(logObject)}, keysAndValues...)
	s.internal.Warnw(msg, args...)
}

// Errorw logs a message with some additional context. The variadic key-value
// pairs are treated as they are in With.
func (s *Logger) Errorw(msg string, logObject L, keysAndValues ...any) {
	args := append([]any{zap.Inline(logObject)}, keysAndValues...)
	s.internal.Errorw(msg, args...)
}

// DPanicw logs a message with some additional context. In development, the
// logger then panics. (See [zap.DPanicLevel] for details.) The variadic key-value
// pairs are treated as they are in With.
func (s *Logger) DPanicw(msg string, logObject L, keysAndValues ...any) {
	args := append([]any{zap.Inline(logObject)}, keysAndValues...)
	s.internal.DPanicw(msg, args...)
}

// Panicw logs a message with some additional context, then panics. The
// variadic key-value pairs are treated as they are in With.
func (s *Logger) Panicw(msg string, logObject L, keysAndValues ...any) {
	args := append([]any{zap.Inline(logObject)}, keysAndValues...)
	s.internal.Panicw(msg, args...)
}

// Fatalw logs a message with some additional context, then calls os.Exit. The
// variadic key-value pairs are treated as they are in With.
func (s *Logger) Fatalw(msg string, logObject L, keysAndValues ...any) {
	args := append([]any{zap.Inline(logObject)}, keysAndValues...)
	s.internal.Fatalw(msg, args...)
}

// Debugln logs a message at [zap.DebugLevel].
// Spaces are always added between arguments.
func (s *Logger) Debugln(args ...any) {
	s.internal.Debugln(args...)
}

// Infoln logs a message at [zap.InfoLevel].
// Spaces are always added between arguments.
func (s *Logger) Infoln(args ...any) {
	s.internal.Infoln(args...)
}

// Warnln logs a message at [zap.WarnLevel].
// Spaces are always added between arguments.
func (s *Logger) Warnln(args ...any) {
	s.internal.Warnln(args...)
}

// Errorln logs a message at [zap.ErrorLevel].
// Spaces are always added between arguments.
func (s *Logger) Errorln(args ...any) {
	s.internal.Errorln(args...)
}

// DPanicln logs a message at [zap.DPanicLevel].
// In development, the logger then panics. (See [zap.DPanicLevel] for details.)
// Spaces are always added between arguments.
func (s *Logger) DPanicln(args ...any) {
	s.internal.DPanicln(args...)
}

// Panicln logs a message at [zap.PanicLevel] and panics.
// Spaces are always added between arguments.
func (s *Logger) Panicln(args ...any) {
	s.internal.Panicln(args...)
}

// Fatalln logs a message at [zap.FatalLevel] and calls os.Exit.
// Spaces are always added between arguments.
func (s *Logger) Fatalln(args ...any) {
	s.internal.Fatalln(args...)
}
