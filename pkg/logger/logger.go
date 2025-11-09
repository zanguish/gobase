package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"

	"gobase/internal/config"
)

var (
	// Logger 是全局的 zap logger 实例
	Logger *zap.Logger
	// Sugar 是全局的 sugared logger 实例
	Sugar *zap.SugaredLogger
)

// Init 初始化日志组件
func Init(cfg config.Log) error {
	// 创建日志目录（如果不存在）
	if err := os.MkdirAll("logs", 0755); err != nil {
		return err
	}

	// 解析日志级别
	level := zapcore.InfoLevel
	if err := level.UnmarshalText([]byte(cfg.Level)); err != nil {
		level = zapcore.InfoLevel
	}

	// 创建控制台编码器配置
	consoleEncoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseColorLevelEncoder,
		EncodeTime:     zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05"),
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	// 创建文件编码器配置
	fileEncoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05"),
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	// 创建控制台核心
	consoleCore := zapcore.NewCore(
		zapcore.NewConsoleEncoder(consoleEncoderConfig),
		zapcore.AddSync(os.Stdout),
		level,
	)

	// 创建文件写入器
	fileWriter := &lumberjack.Logger{
		Filename:   "logs/" + cfg.FileName,
		MaxSize:    cfg.MaxSize,
		MaxAge:     cfg.MaxAge,
		MaxBackups: cfg.MaxBackups,
		Compress:   cfg.Compress,
	}

	// 创建文件核心
	fileCore := zapcore.NewCore(
		zapcore.NewJSONEncoder(fileEncoderConfig),
		zapcore.AddSync(fileWriter),
		level,
	)

	// 创建组合核心
	core := zapcore.NewTee(consoleCore, fileCore)

	// 创建 logger
	Logger = zap.New(core, zap.AddCallerSkip(1))
	Sugar = Logger.Sugar()

	return nil
}

// Sync 同步日志缓冲区
func Sync() error {
	if Logger != nil {
		_ = Logger.Sync()
	}
	return nil
}

// Close 关闭日志组件
func Close() error {
	if Sugar != nil {
		_ = Sugar.Sync()
	}
	if Logger != nil {
		_ = Logger.Sync()
	}
	return nil
}
