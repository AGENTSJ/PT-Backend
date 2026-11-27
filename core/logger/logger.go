// Package logger is the app-wide logger. It is built on log/slog and adds a
// SUCCESS level between INFO and WARN.
//
//	logger.Info("starting server", "port", 8080)
//	logger.Success("connected to database")
//	logger.Warn("slow query", "took", d)
//	logger.Error("payment failed", "error", err)
package logger

import (
	"context"
	"io"
	"log/slog"
	"os"
	"strings"
)

const (
	LevelDebug   = slog.LevelDebug // -4
	LevelInfo    = slog.LevelInfo  // 0
	LevelSuccess = slog.Level(2)
	LevelWarn    = slog.LevelWarn  // 4
	LevelError   = slog.LevelError // 8
)

type Options struct {
	Level  slog.Level
	JSON   bool      // JSON output (production); text output otherwise
	Output io.Writer // defaults to os.Stdout
}

var log = slog.New(newHandler(Options{Level: LevelDebug}))

// Init replaces the default logger. Call it once at startup.
func Init(opts Options) {
	log = slog.New(newHandler(opts))
	slog.SetDefault(log)
}

// ParseLevel turns "debug", "info", "success", "warn" or "error" into a level.
// Unknown values fall back to info.
func ParseLevel(s string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return LevelDebug
	case "success":
		return LevelSuccess
	case "warn", "warning":
		return LevelWarn
	case "error":
		return LevelError
	default:
		return LevelInfo
	}
}

func Debug(msg string, args ...any)   { emit(LevelDebug, msg, args...) }
func Info(msg string, args ...any)    { emit(LevelInfo, msg, args...) }
func Success(msg string, args ...any) { emit(LevelSuccess, msg, args...) }
func Warn(msg string, args ...any)    { emit(LevelWarn, msg, args...) }
func Error(msg string, args ...any)   { emit(LevelError, msg, args...) }

// Log writes at any level, e.g. when the level is decided at runtime.
func Log(level slog.Level, msg string, args ...any) { emit(level, msg, args...) }

// With returns a slog.Logger that adds args to every entry. Use
// logger.Log-style levels on it via l.Log(ctx, logger.LevelSuccess, ...).
func With(args ...any) *slog.Logger { return log.With(args...) }

func emit(level slog.Level, msg string, args ...any) {
	log.Log(context.Background(), level, msg, args...)
}

func newHandler(opts Options) slog.Handler {
	out := opts.Output
	if out == nil {
		out = os.Stdout
	}
	ho := &slog.HandlerOptions{Level: opts.Level, ReplaceAttr: renameLevel}
	if opts.JSON {
		return slog.NewJSONHandler(out, ho)
	}
	return slog.NewTextHandler(out, ho)
}

// renameLevel prints LevelSuccess as "SUCCESS" instead of slog's "INFO+2".
func renameLevel(groups []string, a slog.Attr) slog.Attr {
	if a.Key == slog.LevelKey && len(groups) == 0 {
		if lvl, ok := a.Value.Any().(slog.Level); ok && lvl == LevelSuccess {
			a.Value = slog.StringValue("SUCCESS")
		}
	}
	return a
}
