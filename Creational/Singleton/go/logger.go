package main

import (
	"fmt"
	"sync"
	"time"
)

// LogLevel represents the logging level
type LogLevel int

const (
	LogLevelDEBUG LogLevel = iota
	LogLevelINFO
	LogLevelWARN
	LogLevelERROR
)

func (l LogLevel) String() string {
	switch l {
	case LogLevelDEBUG:
		return "DEBUG"
	case LogLevelINFO:
		return "INFO"
	case LogLevelWARN:
		return "WARN"
	case LogLevelERROR:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

/**
 * Logger (Singleton)
 * 
 * Real-world use case: Application logging
 * Ensures all parts of the application use the same logger instance
 * Used in libraries like logrus, zap, zerolog
 */
type Logger struct {
	logLevel     LogLevel
	logs         []string
	maxLogs      int
	enableConsole bool
	enableFile    bool
	mu            sync.RWMutex // For thread safety
}

var (
	loggerInstance *Logger
	loggerOnce     sync.Once // Ensures thread-safe initialization
)

// GetLoggerInstance returns the singleton logger instance
func GetLoggerInstance() *Logger {
	loggerOnce.Do(func() {
		loggerInstance = &Logger{
			logLevel:      LogLevelINFO,
			logs:          make([]string, 0),
			maxLogs:       1000,
			enableConsole: true,
			enableFile:    false,
		}
		fmt.Println("[Logger] Instance created")
	})
	return loggerInstance
}

// SetLogLevel sets the log level
func (l *Logger) SetLogLevel(level LogLevel) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.logLevel = level
	fmt.Printf("[Logger] Log level set to: %s\n", level)
}

// GetLogLevel returns the current log level
func (l *Logger) GetLogLevel() LogLevel {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.logLevel
}

// log logs a message (internal method)
func (l *Logger) log(level LogLevel, message string, args ...interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()

	timestamp := time.Now().Format(time.RFC3339)
	logMessage := fmt.Sprintf("[%s] [%s] %s", timestamp, level, message)
	
	if len(args) > 0 {
		logMessage += fmt.Sprintf(" %v", args)
	}

	// Add to logs array
	l.logs = append(l.logs, logMessage)
	if len(l.logs) > l.maxLogs {
		l.logs = l.logs[1:] // Remove oldest log
	}

	// Output to console if enabled
	if l.enableConsole {
		switch level {
		case LogLevelDEBUG:
			fmt.Printf("[DEBUG] %s\n", logMessage)
		case LogLevelINFO:
			fmt.Printf("[INFO] %s\n", logMessage)
		case LogLevelWARN:
			fmt.Printf("[WARN] %s\n", logMessage)
		case LogLevelERROR:
			fmt.Printf("[ERROR] %s\n", logMessage)
		}
	}

	// Write to file if enabled
	if l.enableFile {
		// File writing logic would go here
	}
}

// shouldLog checks if should log based on log level
func (l *Logger) shouldLog(level LogLevel) bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return level >= l.logLevel
}

// Debug logs a debug message
func (l *Logger) Debug(message string, args ...interface{}) {
	if l.shouldLog(LogLevelDEBUG) {
		l.log(LogLevelDEBUG, message, args...)
	}
}

// Info logs an info message
func (l *Logger) Info(message string, args ...interface{}) {
	if l.shouldLog(LogLevelINFO) {
		l.log(LogLevelINFO, message, args...)
	}
}

// Warn logs a warning message
func (l *Logger) Warn(message string, args ...interface{}) {
	if l.shouldLog(LogLevelWARN) {
		l.log(LogLevelWARN, message, args...)
	}
}

// Error logs an error message
func (l *Logger) Error(message string, args ...interface{}) {
	if l.shouldLog(LogLevelERROR) {
		l.log(LogLevelERROR, message, args...)
	}
}

// GetLogs returns all logs (returns a copy)
func (l *Logger) GetLogs() []string {
	l.mu.RLock()
	defer l.mu.RUnlock()
	logsCopy := make([]string, len(l.logs))
	copy(logsCopy, l.logs)
	return logsCopy
}

// ClearLogs clears all logs
func (l *Logger) ClearLogs() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.logs = make([]string, 0)
	fmt.Println("[Logger] Logs cleared")
}

// SetConsoleOutput enables/disables console output
func (l *Logger) SetConsoleOutput(enabled bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.enableConsole = enabled
}

// SetFileOutput enables/disables file output
func (l *Logger) SetFileOutput(enabled bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.enableFile = enabled
}

