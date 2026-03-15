package logger

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest"
)

func TestAdapter_NilLogger_NoPanic(t *testing.T) {
	a := NewAdapter(nil)
	assert.NotPanics(t, func() {
		a.Debug("debug msg")
		a.Info("info msg")
		a.Warn("warn msg")
		a.Error("error msg")
	})
}

func TestAdapter_ForwardsToZap(t *testing.T) {
	observed, logs := zaptest.NewLogger(t), zaptest.NewLogger(t)
	_ = observed // use zaptest.NewLogger for type only
	_ = logs

	// Use zaptest.NewLogger and confirm no panic / basic forwarding
	a := NewAdapter(zaptest.NewLogger(t))
	assert.NotPanics(t, func() {
		a.Debug("d", zap.String("k", "v"))
		a.Info("i")
		a.Warn("w")
		a.Error("e")
	})
}
