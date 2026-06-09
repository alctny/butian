// Package logger 提供了一個簡單的日誌記錄器，支援不同的日誌級別（DEBUG、INFO、WARN、ERROR）和可選的時間戳記。
package logger

import (
	"fmt"
	"log/slog"
	"os"
	"time"
)

// Logger 是全局日誌記錄器
var Logger *slog.Logger

func init() {
	err := os.MkdirAll("debug", os.ModePerm)
	if err != nil {
		fmt.Fprint(os.Stderr, "create log error: ", err)
		os.Exit(1)
	}

	fn := fmt.Sprintf("debug/%s.log", time.Now().Format("2006-01-02"))
	logFile, err := os.OpenFile(fn, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		fmt.Fprint(os.Stderr, "create log file error: ", err)
		os.Exit(1)
	}
	// defer logFile.Close()

	opts := &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}
	Logger = slog.New(slog.NewJSONHandler(logFile, opts))
}

// Debug 記錄調試級別的日誌
func Debug(msg string, args ...any) {
	Logger.Debug(msg, args...)
}

// Info 記錄信息級別的日誌
func Info(msg string, args ...any) {
	Logger.Info(msg, args...)
}

// Warn 錯誤但不致命
func Warn(msg string, args ...any) {
	Logger.Warn(msg, args...)
}

// Error 錯誤且致命
func Error(msg string, args ...any) {
	Logger.Error(msg, args...)
}
