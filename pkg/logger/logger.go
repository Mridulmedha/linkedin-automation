package logger

import (
	"fmt"
	"log"
	"os"
	"time"
)

type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
)

type Logger struct {
	level  LogLevel
	file   *os.File
	logger *log.Logger
}

func NewLogger() *Logger {
	// Create logs directory if it doesn't exist
	os.MkdirAll("logs", 0755)

	// Open log file
	logFile, err := os.OpenFile(
		"logs/automation.log",
		os.O_CREATE|os.O_WRONLY|os.O_APPEND,
		0666,
	)
	if err != nil {
		log.Printf("Failed to open log file: %v", err)
		logFile = nil
	}

	return &Logger{
		level:  INFO,
		file:   logFile,
		logger: log.New(os.Stdout, "", 0),
	}
}

func (l *Logger) log(level LogLevel, message string) {
	if level < l.level {
		return
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	levelStr := [...]string{"DEBUG", "INFO", "WARN", "ERROR"}[level]
	
	logMessage := fmt.Sprintf("[%s] [%s] %s", timestamp, levelStr, message)

	// Print to console with color
	l.printColored(level, logMessage)

	// Write to file
	if l.file != nil {
		l.file.WriteString(logMessage + "\n")
	}
}

func (l *Logger) printColored(level LogLevel, message string) {
	colors := map[LogLevel]string{
		DEBUG: "\033[36m", // Cyan
		INFO:  "\033[32m", // Green
		WARN:  "\033[33m", // Yellow
		ERROR: "\033[31m", // Red
	}
	reset := "\033[0m"

	fmt.Printf("%s%s%s\n", colors[level], message, reset)
}

func (l *Logger) Debug(message string) {
	l.log(DEBUG, message)
}

func (l *Logger) Info(message string) {
	l.log(INFO, message)
}

func (l *Logger) Warn(message string) {
	l.log(WARN, message)
}

func (l *Logger) Error(message string) {
	l.log(ERROR, message)
}

func (l *Logger) Close() {
	if l.file != nil {
		l.file.Close()
	}
}
