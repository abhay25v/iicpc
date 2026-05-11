package logger

import (
    "io"
    "os"

    "github.com/rs/zerolog"
    "github.com/rs/zerolog/log"
)

func New(level string) zerolog.Logger {
    out := zerolog.ConsoleWriter{Out: os.Stdout}
    zerolog.SetGlobalLevel(parseLevel(level))
    l := zerolog.New(out).With().Timestamp().Logger()
    // replace global logger for libraries
    log.Logger = l
    return l
}

func parseLevel(l string) zerolog.Level {
    switch l {
    case "debug":
        return zerolog.DebugLevel
    case "warn":
        return zerolog.WarnLevel
    case "error":
        return zerolog.ErrorLevel
    default:
        return zerolog.InfoLevel
    }
}

// Writer helper
func Writer(w io.Writer) zerolog.LevelWriter { return zerolog.New(w) }
