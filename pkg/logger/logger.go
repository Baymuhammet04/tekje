package logger

import (
 "fmt"

 "go.uber.org/zap"
 "go.uber.org/zap/zapcore"
)

// Logger defines a needed logging methods.
type Logger interface {
 Info(msg string, fields ...zap.Field)
 Debug(msg string, fields ...zap.Field)
 Warn(msg string, fields ...zap.Field)
 Error(msg string, fields ...zap.Field)
}

type ZapLogger struct {
 logger *zap.Logger
}

// NewZapLogger creates and returns a new instance of ZapLogger.
func NewZapLogger() (*ZapLogger, error) {
 config := zap.NewProductionConfig()
 config.DisableStacktrace = true
 config.Development = false
 config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
 config.EncoderConfig.EncodeCaller = zapcore.FullCallerEncoder
 config.OutputPaths = []string{"stdout"}

 zapLogger, err := config.Build(zap.AddCaller(), zap.AddCallerSkip(1))
 if err != nil {
  return nil, fmt.Errorf("error in config.Build: %w", err)
 }

 return &ZapLogger{logger: zapLogger}, nil
}

// Info logs an info message.
func (z *ZapLogger) Info(msg string, fields ...zap.Field) {
 z.logger.Info(msg, fields...)
}

// Debug logs a debug message.
func (z *ZapLogger) Debug(msg string, fields ...zap.Field) {
 z.logger.Debug(msg, fields...)
}

// Warn logs a warning message.
func (z *ZapLogger) Warn(msg string, fields ...zap.Field) {
 z.logger.Warn(msg, fields...)
}

// Error logs an error message.
func (z *ZapLogger) Error(msg string, fields ...zap.Field) {
 z.logger.Error(msg, fields...)}