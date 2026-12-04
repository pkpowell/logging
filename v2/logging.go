package logging

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/lmittmann/tint"
)

var level = new(slog.LevelVar) // INFO

type Options struct {
	Verbose bool
	JSON    bool
	Colour  bool
}

func init() { Configure(Options{}) }

func Configure(o Options) {
	if o.Verbose {
		level.Set(slog.LevelDebug)
	}

	var h slog.Handler
	if o.JSON {
		h = slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
			Level: level, AddSource: o.Verbose,
		})
	} else {

		h = tint.NewHandler(os.Stderr, &tint.Options{
			Level:      level,
			AddSource:  o.Verbose,
			NoColor:    !o.Colour,
			TimeFormat: time.TimeOnly,

			ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
				if len(groups) == 0 && a.Key == slog.LevelKey {
					if l, ok := a.Value.Any().(slog.Level); ok && l == slog.LevelDebug {
						return tint.Attr(13, slog.String(a.Key, "DBG")) // magenta
					}
				}
				return a
			},
		})
	}
	slog.SetDefault(slog.New(h))
}

func logf(l slog.Level, format string, args ...any) {
	ctx := context.Background()
	lg := slog.Default()
	if !lg.Enabled(ctx, l) {
		return
	}
	var pcs [1]uintptr
	runtime.Callers(3, pcs[:]) // skip Callers, logf, and the wrapper
	msg := format
	if len(args) > 0 {
		msg = fmt.Sprintf(format, args...)
	}
	r := slog.NewRecord(time.Now(), l, msg, pcs[0])
	_ = lg.Handler().Handle(ctx, r)
}

func logp(format string, args ...any) {
	msg := format
	if len(args) > 0 {
		msg = fmt.Sprintf(format, args...)
	}

	fmt.Fprintln(os.Stderr, msg)
}

func Plainf(f string, a ...any) { logp(f, a...) }
func Infof(f string, a ...any)  { logf(slog.LevelInfo, f, a...) }
func Warnf(f string, a ...any)  { logf(slog.LevelWarn, f, a...) }
func Errorf(f string, a ...any) { logf(slog.LevelError, f, a...) }
func Debugf(f string, a ...any) { logf(slog.LevelDebug, f, a...) }

func Plain(f string, a ...any) { logp(f, a...) }
func Info(a ...string)         { logf(slog.LevelInfo, "%s", strings.Join(a, " ")) }
func Warn(a ...string)         { logf(slog.LevelWarn, "%s", strings.Join(a, " ")) }
func Error(a ...string)        { logf(slog.LevelError, "%s", strings.Join(a, " ")) }
func Debug(a ...string)        { logf(slog.LevelDebug, "%s", strings.Join(a, " ")) }
