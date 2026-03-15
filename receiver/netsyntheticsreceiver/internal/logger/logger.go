package logger

import "go.uber.org/zap"

// Adapter wraps a zap.Logger so callers can depend on a small interface that is
// easy to mock in tests and aligns with Collector logging.
type Adapter struct {
	log *zap.Logger
}

// NewAdapter returns a new logger adapter.
func NewAdapter(l *zap.Logger) *Adapter {
	return &Adapter{log: l}
}

func (a *Adapter) Debug(msg string, fields ...zap.Field) {
	if a.log != nil {
		a.log.Debug(msg, fields...)
	}
}

func (a *Adapter) Info(msg string, fields ...zap.Field) {
	if a.log != nil {
		a.log.Info(msg, fields...)
	}
}

func (a *Adapter) Warn(msg string, fields ...zap.Field) {
	if a.log != nil {
		a.log.Warn(msg, fields...)
	}
}

func (a *Adapter) Error(msg string, fields ...zap.Field) {
	if a.log != nil {
		a.log.Error(msg, fields...)
	}
}

