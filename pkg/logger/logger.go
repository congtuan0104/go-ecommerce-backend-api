package logger

import (
	"errors"
	"fmt"
	"os"
	"syscall"

	"github.com/congtuan0104/go-ecommerce-backend-api/pkg/setting"
	"github.com/natefinch/lumberjack"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type LoggerZap struct {
	*zap.Logger
	file *lumberjack.Logger
}

func NewLogger(config setting.LoggerSetting) (*LoggerZap, error) {
	encoder := getEncoderLog(config.Format)
	logLevel, err := zapcore.ParseLevel(config.LogLevel)
	if err != nil {
		return nil, fmt.Errorf("Lỗi đọc cấu hình level log: %w", err)
	}

	writers := []zapcore.WriteSyncer{
		zapcore.Lock(os.Stdout),
	}

	var hook *lumberjack.Logger
	// cấu hình ghi log ra file
	if config.EnableFile {
		hook = &lumberjack.Logger{
			Filename:   config.FileLogName,
			MaxSize:    config.MaxSize,
			MaxBackups: config.MaxBackups,
			MaxAge:     config.MaxAge,
			Compress:   config.Compress,
		}

		writers = append(writers, zapcore.AddSync(hook))
	}

	core := zapcore.NewCore(
		encoder,
		zapcore.NewMultiWriteSyncer(writers...),
		logLevel,
	)

	return &LoggerZap{
		Logger: zap.New(
			core,
			zap.AddCaller(),
			zap.AddStacktrace(zap.ErrorLevel),
		),
		file: hook,
	}, nil
}

func getEncoderLog(format string) zapcore.Encoder {
	encodeConfig := zap.NewProductionEncoderConfig()

	encodeConfig.TimeKey = "time"                          // ts -> Time
	encodeConfig.EncodeTime = zapcore.ISO8601TimeEncoder   // in ISO8601 format
	encodeConfig.EncodeLevel = zapcore.CapitalLevelEncoder // in hoa level log
	encodeConfig.EncodeCaller = zapcore.ShortCallerEncoder // in short path file

	if format == "console" {
		return zapcore.NewConsoleEncoder(encodeConfig)
	}

	return zapcore.NewJSONEncoder(encodeConfig)
}

func (l *LoggerZap) Close() error {
	var errs []error

	if err := l.Sync(); err != nil {
		if !errors.Is(err, syscall.EINVAL) &&
			!errors.Is(err, syscall.ENOTTY) {
			errs = append(errs, err)
		}
	}

	if l.file != nil {
		if err := l.file.Close(); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}
