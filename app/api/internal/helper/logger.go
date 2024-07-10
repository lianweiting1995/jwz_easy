package helper

import (
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"
)

type Logger struct {
	Name string
	Ctx  context.Context
}

// Debug logs a message at Debug level.
func (l Logger) Debug(args ...interface{}) {
	g.Log(l.Name).Debug(l.Ctx, args)
}

// Info logs a message at Info level.
func (l Logger) Info(args ...interface{}) {
	g.Log(l.Name).Info(l.Ctx, args)
}

// Warn logs a message at Warning level.
func (l Logger) Warn(args ...interface{}) {
	g.Log(l.Name).Warning(l.Ctx, args)
}

// Error logs a message at Error level.
func (l Logger) Error(args ...interface{}) {
	g.Log(l.Name).Error(l.Ctx, args)
}

// Fatal logs a message at Fatal level
// and process will exit with status set to 1.
func (l Logger) Fatal(args ...interface{}) {
	g.Log(l.Name).Fatal(l.Ctx, args)
}
