package logger

import (
    "os"
    "github.com/rs/zerolog"
)

func New(level string) zerolog.Logger {
    zerolog.SetGlobalLevel(parseLevel(level))
    return zerolog.New(os.Stdout).With().Timestamp().Logger()
}

func parseLevel(level string) zerolog.Level {
    switch level {
    case "debug":
        return zerolog.DebugLevel
    case "info":
        return zerolog.InfoLevel
    case "warn":
        return zerolog.WarnLevel
    case "error":
        return zerolog.ErrorLevel
    default:
        return zerolog.InfoLevel
    }
}