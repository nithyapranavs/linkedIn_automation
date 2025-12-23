package utils

import (
	"fmt"
	"log"
	"os"
	"time"
)

// Logger wraps standard logging with timestamps and levels
type Logger struct {
	*log.Logger
}

// NewLogger creates a new logger instance
func NewLogger() *Logger {
	return &Logger{
		Logger: log.New(os.Stdout, "", 0),
	}
}

// Info logs an info message
func (l *Logger) Info(format string, v ...interface{}) {
	l.Printf("[INFO] [%s] %s", time.Now().Format("15:04:05"), fmt.Sprintf(format, v...))
}

// Error logs an error message
func (l *Logger) Error(format string, v ...interface{}) {
	l.Printf("[ERROR] [%s] %s", time.Now().Format("15:04:05"), fmt.Sprintf(format, v...))
}

// Warn logs a warning message
func (l *Logger) Warn(format string, v ...interface{}) {
	l.Printf("[WARN] [%s] %s", time.Now().Format("15:04:05"), fmt.Sprintf(format, v...))
}

// Debug logs a debug message
func (l *Logger) Debug(format string, v ...interface{}) {
	l.Printf("[DEBUG] [%s] %s", time.Now().Format("15:04:05"), fmt.Sprintf(format, v...))
}

