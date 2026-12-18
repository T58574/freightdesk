package logger

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Subsystem string

const (
	SubsystemCore     Subsystem = "BACKEND:CORE"
	SubsystemDB       Subsystem = "BACKEND:DB"
	SubsystemHTTP     Subsystem = "BACKEND:HTTP"
	SubsystemRadar    Subsystem = "BACKEND:RADAR"
	SubsystemCrypto   Subsystem = "BACKEND:CRYPTO"
	SubsystemFrontend Subsystem = "FRONTEND"
	SubsystemWorker   Subsystem = "WORKER:OCR"
	SubsystemLauncher Subsystem = "LAUNCHER"
)

type Level string

const (
	LevelDebug Level = "DEBUG"
	LevelInfo  Level = "INFO"
	LevelWarn  Level = "WARN"
	LevelError Level = "ERROR"
)

// JSONLogEntry формат для структурированных логов (Grafana Loki, ELK, Promtail)
type JSONLogEntry struct {
	Timestamp string                 `json:"timestamp"`
	Source    string                 `json:"source"`
	Subsystem string                 `json:"subsystem"`
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	Fields    map[string]interface{} `json:"fields,omitempty"`
}

type Logger struct {
	mu           sync.Mutex
	consoleOut   io.Writer
	backendFile  *os.File
	frontendFile *os.File
	combinedFile *os.File
	jsonFile     *os.File
}

var globalLogger *Logger
var once sync.Once

// InitLogger инициализирует глобальный логгер с записью в папку logs/
func InitLogger(logsDir string) (*Logger, error) {
	var initErr error
	once.Do(func() {
		if logsDir == "" {
			logsDir = "logs"
		}
		if err := os.MkdirAll(logsDir, 0755); err != nil {
			initErr = fmt.Errorf("failed to create logs dir: %w", err)
			return
		}

		backendPath := filepath.Join(logsDir, "backend.log")
		bFile, err := os.OpenFile(backendPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			initErr = fmt.Errorf("failed to open backend.log: %w", err)
			return
		}

		frontendPath := filepath.Join(logsDir, "frontend.log")
		fFile, err := os.OpenFile(frontendPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			initErr = fmt.Errorf("failed to open frontend.log: %w", err)
			return
		}

		combinedPath := filepath.Join(logsDir, "combined.log")
		cFile, err := os.OpenFile(combinedPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			initErr = fmt.Errorf("failed to open combined.log: %w", err)
			return
		}

		jsonPath := filepath.Join(logsDir, "app.json.log")
		jFile, err := os.OpenFile(jsonPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			initErr = fmt.Errorf("failed to open app.json.log: %w", err)
			return
		}

		globalLogger = &Logger{
			consoleOut:   os.Stdout,
			backendFile:  bFile,
			frontendFile: fFile,
			combinedFile: cFile,
			jsonFile:     jFile,
		}
	})

	return globalLogger, initErr
}

func Get() *Logger {
	if globalLogger == nil {
		_, _ = InitLogger("logs")
	}
	return globalLogger
}

func (l *Logger) log(subsystem Subsystem, level Level, msg string, fields map[string]interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now().Format("2006-01-02 15:04:05")
	formatted := fmt.Sprintf("[%s] [%s] [%s] %s\n", now, subsystem, level, msg)

	// Вывод в консоль
	if l.consoleOut != nil {
		fmt.Fprint(l.consoleOut, formatted)
	}

	// Единый комбинированный журнал
	if l.combinedFile != nil {
		fmt.Fprint(l.combinedFile, formatted)
	}

	// Разделение фронтенда и бэкенда
	if subsystem == SubsystemFrontend {
		if l.frontendFile != nil {
			fmt.Fprint(l.frontendFile, formatted)
		}
	} else {
		if l.backendFile != nil {
			fmt.Fprint(l.backendFile, formatted)
		}
	}

	// Запись структурированного JSON для аналитики
	if l.jsonFile != nil {
		entry := JSONLogEntry{
			Timestamp: now,
			Source:    "doclogista",
			Subsystem: string(subsystem),
			Level:     string(level),
			Message:   msg,
			Fields:    fields,
		}
		if b, err := json.Marshal(entry); err == nil {
			l.jsonFile.Write(append(b, '\n'))
		}
	}
}

func (l *Logger) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.backendFile != nil {
		l.backendFile.Close()
	}
	if l.frontendFile != nil {
		l.frontendFile.Close()
	}
	if l.combinedFile != nil {
		l.combinedFile.Close()
	}
	if l.jsonFile != nil {
		l.jsonFile.Close()
	}
}

// Удобные хелперы для логирования
func Info(subsystem Subsystem, format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	Get().log(subsystem, LevelInfo, msg, nil)
}

func Warn(subsystem Subsystem, format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	Get().log(subsystem, LevelWarn, msg, nil)
}

func Error(subsystem Subsystem, format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	Get().log(subsystem, LevelError, msg, nil)
}

func Debug(subsystem Subsystem, format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	Get().log(subsystem, LevelDebug, msg, nil)
}

func LogWithFields(subsystem Subsystem, level Level, msg string, fields map[string]interface{}) {
	Get().log(subsystem, level, msg, fields)
}
