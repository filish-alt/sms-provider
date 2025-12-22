package logger

import (
	"github.com/joomcode/errorx"
	"go.uber.org/zap"
)

func LogError(err error, contextField map[string]any) {
	if err == nil {
		return
	}

	// If it's an errorx.error → extract structured fields
	if ex, ok := err.(*errorx.Error); ok {
		fields := []zap.Field{
			zap.String("error_type", ex.Type().FullName()),
			zap.String("type", ex.Type().String()),
			zap.String("message", ex.Message()),
		}

		for k, v := range contextField {
			fields = append(fields, zap.Any(k, v))
		}
		Log.Error("wallet-error", fields...)
		return
	}
	Log.Error("general-error",
		zap.String("message", err.Error()),
		zap.Any("context", contextField),
	)
}

// LogInfo logs structured informational messages (with ID support)
func LogInfo(msg string, contextField map[string]any) {
	fields := []zap.Field{}

	if id, ok := contextField["id"]; ok {
		fields = append(fields, zap.Any("id", id))
	}

	// Add all context fields
	for k, v := range contextField {
		if k == "id" {
			continue
		}
		fields = append(fields, zap.Any(k, v))
	}

	Log.Info(msg, fields...)
}