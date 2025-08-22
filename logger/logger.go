package logger

import (
	"errors"
	"fmt"
	"log"
	"os"
)

type Logger struct {
	infoLogger  *log.Logger
	errorLogger *log.Logger
	file        *os.File
}

func NewLogger(filename string) (*Logger, error) {
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения файла: %w", err)
	}

	infoLogger := log.New(file, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
	errorLogger := log.New(file, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)

	return &Logger{
		infoLogger:  infoLogger,
		errorLogger: errorLogger,
		file:        file,
	}, nil
}

func (l *Logger) Info(msg string) error {
	if l.infoLogger != nil {
		l.infoLogger.Output(2, msg)
		return nil
	} else {
		return errors.New("регистратор информации не инициализирован")
	}
}

func (l *Logger) Error(msg string) error {
	if l.errorLogger != nil {
		l.errorLogger.Output(2, msg)
		return nil
	} else {
		return errors.New("регистратор ошибок не инициализирован")
	}
}

func (l *Logger) Close() error {
	if err := l.file.Close(); err != nil {
		return fmt.Errorf("ошибка при закрытии файла: %v", err)
	}
	return nil
}
