package main

import (
	"io"
	"log/slog"
	"os"
)

type Logger struct {
	*slog.Logger
	file *os.File
}

func createLogger(logfile string) *Logger {
	var writers []io.Writer
	writers = append(writers, os.Stdout)
	file, err := os.OpenFile("piac.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		slog.Error("Failed to open logfile.")
		return nil
	}
	writers = append(writers, file)
	outputs := io.MultiWriter(writers...)
	handler := slog.NewTextHandler(outputs, nil)
	logger := slog.New(handler)
	return &Logger{
		Logger: logger,
		file: file,
	}
}

func (l *Logger) Close() {
	if l.file != nil {
		l.file.Close()
	}
}
