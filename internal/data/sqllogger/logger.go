package sqllogger

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

// Writer implements io.Writer for SQL query logging to daily files
type Writer struct {
	logDir string
}

// NewWriter creates a new SQL log writer
func NewWriter(logDir string) *Writer {
	return &Writer{logDir: logDir}
}

// Write implements io.Writer interface
func (w *Writer) Write(p []byte) (n int, err error) {
	// Create log directory if it doesn't exist
	if err := os.MkdirAll(w.logDir, 0755); err != nil {
		log.Printf("Failed to create log directory: %v", err)
		return 0, err
	}

	// Generate log file name based on current date
	now := time.Now()
	logFile := filepath.Join(w.logDir, fmt.Sprintf("sql-%s.log", now.Format("2006-01-02")))

	// Open log file in append mode
	f, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("Failed to open log file: %v", err)
		return 0, err
	}
	defer f.Close()

	// Add timestamp prefix
	timestamp := now.Format("2006-01-02 15:04:05.000")
	logEntry := fmt.Sprintf("[%s] %s", timestamp, string(p))

	// Write to file
	return f.WriteString(logEntry)
}
