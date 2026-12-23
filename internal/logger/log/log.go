package log

import (
	"context"
	"log/slog"
	"os"
	"strings"
	"sync/atomic"
	"time"
	_ "time/tzdata"

	"github.com/lmittmann/tint"
)

const (
	LevelTrace = slog.Level(-8)
	LevelFatal = slog.Level(12)
)

var levelByString = map[string]slog.Level{
	"TRACE": LevelTrace,
	"FATAL": LevelFatal,
}
var stringByLevel = map[slog.Level]string{
	LevelTrace: "TRACE",
	LevelFatal: "FATAL",
}

type Level struct {
	l slog.Level
}

func (l Level) Level() slog.Level {
	return l.l
}

func (l Level) String() string {
	if str, ok := stringByLevel[l.l]; ok {
		return str
	}
	return l.l.String()
}

func (l *Level) UnmarshalText(data []byte) error {
	if level, ok := levelByString[strings.ToUpper(string(data))]; ok {
		l.l = level
		return nil
	}
	return l.l.UnmarshalText(data)
}

type Logger struct {
	L   *slog.Logger
	ctx context.Context
}

// lazyHandler defers binding args to the base logger until a record is
// handled, so loggers that never log do not pay for preformatting the args.
type lazyHandler struct {
	base  *slog.Logger
	args  []any
	bound atomic.Pointer[boundHandler]
}

type boundHandler struct {
	slog.Handler
}

func (h *lazyHandler) handler() slog.Handler {
	if b := h.bound.Load(); b != nil {
		return b.Handler
	}
	b := &boundHandler{h.base.With(h.args...).Handler()}
	if h.bound.CompareAndSwap(nil, b) {
		return b.Handler
	}
	return h.bound.Load().Handler
}

// Binding attributes does not change the level check.
func (h *lazyHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.base.Handler().Enabled(ctx, level)
}

func (h *lazyHandler) Handle(ctx context.Context, r slog.Record) error {
	return h.handler().Handle(ctx, r)
}

func (h *lazyHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h.handler().WithAttrs(attrs)
}

func (h *lazyHandler) WithGroup(name string) slog.Handler {
	return h.handler().WithGroup(name)
}

// New binds args on first use, not at call time; args must not change after
// the call.
func New(ctx context.Context, args ...any) *Logger {
	return &Logger{L: slog.New(&lazyHandler{base: slog.Default(), args: args}), ctx: ctx}
}

func (l *Logger) With(args ...any) *Logger {
	return &Logger{L: l.L.With(args...), ctx: l.ctx}
}

func (l *Logger) WithCtx(ctx context.Context, args ...any) *Logger {
	return &Logger{L: l.L.With(args...), ctx: ctx}
}

func (l *Logger) Log(level slog.Level, msg string, args ...any) {
	l.L.Log(l.ctx, level, msg, args...)
}

func (l *Logger) Trace(msg string, args ...any) {
	l.Log(LevelTrace, msg, args...)
}

func (l *Logger) Debug(msg string, args ...any) {
	l.Log(slog.LevelDebug, msg, args...)
}

func (l *Logger) Info(msg string, args ...any) {
	l.Log(slog.LevelInfo, msg, args...)
}

func (l *Logger) Warn(msg string, args ...any) {
	l.Log(slog.LevelWarn, msg, args...)
}

func (l *Logger) Error(msg string, args ...any) {
	l.Log(slog.LevelError, msg, args...)
}

func (l *Logger) Fatal(msg string, args ...any) {
	l.Log(LevelFatal, msg, args...)
	os.Exit(1)
}

func getReplaceAttr(isPretty bool) func(groups []string, a slog.Attr) slog.Attr {
	if isPretty {
		tintedStringByLevel := map[slog.Level]slog.Attr{
			LevelTrace: tint.Attr(145, slog.String("level", "TRC")),
			LevelFatal: tint.Attr(160, slog.String("level", "FTL")),
		}

		return func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.LevelKey {
				if level, ok := a.Value.Any().(slog.Level); ok {
					if tintedAttr, ok := tintedStringByLevel[level]; ok {
						return tintedAttr
					}
				}
			}
			if duration, ok := a.Value.Any().(time.Duration); ok {
				a.Value = slog.StringValue(duration.String())
			}
			return a
		}
	}

	stringValueByLevel := map[slog.Level]slog.Value{
		LevelTrace: slog.StringValue("TRACE"),
		LevelFatal: slog.StringValue("FATAL"),
	}

	return func(groups []string, a slog.Attr) slog.Attr {
		if a.Key == slog.LevelKey {
			if level, ok := a.Value.Any().(slog.Level); ok {
				if strVal, ok := stringValueByLevel[level]; ok {
					a.Value = strVal
				}
			}
		}
		return a
	}
}

var JSONReplaceAttr = getReplaceAttr(false)
var PrettyReplaceAttr = getReplaceAttr(true)
