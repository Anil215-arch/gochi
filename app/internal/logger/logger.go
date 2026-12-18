package logger

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/pkgerrors"
	"github.com/sriniously/referral-system/internal/config"
)

func NewLogger(cfg *config.ObservabilityConfig) zerolog.Logger {
	var level zerolog.Level
	switch cfg.GetLogLevel() {
	case "debug":
		level = zerolog.DebugLevel
	case "warn":
		level = zerolog.WarnLevel
	case "error":
		level = zerolog.ErrorLevel
	default:
		level = zerolog.InfoLevel
	}

	zerolog.TimeFieldFormat = "2006-01-02 15:04:05"
	zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack

	noColor := os.Getenv("NO_COLOR") != ""
	writer := zerolog.ConsoleWriter{
		Out:        os.Stdout,
		NoColor:    noColor,
		TimeFormat: zerolog.TimeFieldFormat,
		PartsOrder: []string{
			zerolog.TimestampFieldName,
			zerolog.LevelFieldName,
			"service",
			zerolog.MessageFieldName,
		},
		FormatLevel: func(value interface{}) string {
			level := strings.ToLower(fmt.Sprint(value))
			color := "\x1b[32m"
			switch level {
			case "debug":
				color = "\x1b[36m"
			case "warn":
				color = "\x1b[33m"
			case "error", "fatal", "panic":
				color = "\x1b[31m"
			}
			formatted := fmt.Sprintf("%-5s", strings.ToUpper(level))
			return colorize(formatted, color, noColor) + " |"
		},
		FormatTimestamp: func(value interface{}) string {
			return colorize(fmt.Sprint(value), "\x1b[90m", noColor) + " |"
		},
		FormatPartValueByName: func(value interface{}, name string) string {
			if name == "service" {
				return colorize(fmt.Sprintf("%-20s", value), "\x1b[36m", noColor) + " |"
			}
			return fmt.Sprint(value)
		},
	}
	if cfg.IsProduction() && cfg.Logging.Format == "json" {
		return zerolog.New(os.Stdout).Level(level).With().Timestamp().
			Str("service", cfg.ServiceName).Str("environment", cfg.Environment).Logger()
	}

	logger := zerolog.New(writer).Level(level).With().Timestamp().
		Str("service", cfg.ServiceName).Str("environment", cfg.Environment).Logger()
	return logger
}

func colorize(value, color string, disabled bool) string {
	if disabled {
		return value
	}
	return color + value + "\x1b[0m"
}

func NewPgxLogger(level zerolog.Level) zerolog.Logger {
	writer := zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: "2006-01-02 15:04:05",
		FormatFieldValue: func(i any) string {
			switch value := i.(type) {
			case string:
				if len(value) > 200 {
					return value[:200] + "..."
				}
				return value
			case []byte:
				var obj interface{}
				if err := json.Unmarshal(value, &obj); err == nil {
					pretty, _ := json.MarshalIndent(obj, "", "    ")
					return "\n" + string(pretty)
				}
				return string(value)
			default:
				return fmt.Sprintf("%v", value)
			}
		},
	}
	return zerolog.New(writer).Level(level).With().Timestamp().Str("component", "database").Logger()
}

func GetPgxTraceLogLevel(level zerolog.Level) int {
	switch level {
	case zerolog.DebugLevel:
		return 6
	case zerolog.InfoLevel:
		return 4
	case zerolog.WarnLevel:
		return 3
	case zerolog.ErrorLevel:
		return 2
	default:
		return 0
	}
}
