package logging

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/natefinch/lumberjack"
	"github.com/rs/zerolog"
)

type Config struct {
	ConsoleOutput bool   `json:"console_output"`
	FileOutput    bool   `json:"file_output"`
	LogLevel      string `json:"log_level"`
	LogFile       string `json:"log_file"`
	MaxSize       int    `json:"max_size"`
	PrettyPrint   bool   `json:"pretty_print"`
	Caller        bool   `json:"caller"`
}

var DefaultConfig = Config{
	ConsoleOutput: true,
	FileOutput:    false,
	LogLevel:      "debug",
	LogFile:       "",
	MaxSize:       0,
	PrettyPrint:   true,
}

func New(cfg Config) (zerolog.Logger, error) {
	var writers []io.Writer

	if cfg.ConsoleOutput {
		if cfg.PrettyPrint {
			consoleWriter := zerolog.ConsoleWriter{
				Out: os.Stderr,
			}
			writers = append(writers, consoleWriter)
		} else {
			writers = append(writers, os.Stderr)
		}
	}

	if cfg.FileOutput {
		fileWriter := &lumberjack.Logger{
			Filename:  cfg.LogFile,
			MaxSize:   cfg.MaxSize,
			LocalTime: true,
		}
		writers = append(writers, fileWriter)
	}

	writer := io.MultiWriter(writers...)

	level, err := parseLevel(cfg.LogLevel)
	if err != nil {
		return zerolog.New(io.Discard), err
	}

	logger := zerolog.New(writer).
		Level(level).
		With().Timestamp().Logger()

	if cfg.Caller {
		logger = logger.With().Caller().Logger()
	}

	return logger, nil
}

type Adapter struct {
	Logger *zerolog.Logger
	Level  zerolog.Level
}

func (a *Adapter) Write(p []byte) (n int, err error) {
	msg := string(p)
	return a.WriteStr(msg)
}

func (a *Adapter) WriteStr(msg string) (n int, err error) {
	if len(msg) > 0 && msg[len(msg)-1] == '\n' {
		msg = msg[:len(msg)-1]
	}
	switch a.Level {
	case zerolog.DebugLevel:
		a.Logger.Debug().Msg(msg)
	case zerolog.InfoLevel:
		a.Logger.Info().Msg(msg)
	case zerolog.WarnLevel:
		a.Logger.Warn().Msg(msg)
	case zerolog.ErrorLevel:
		a.Logger.Error().Msg(msg)
	case zerolog.FatalLevel:
		a.Logger.Fatal().Msg(msg)
	}
	return len(msg), nil
}

func (a *Adapter) Println(v ...interface{}) {
	msg := fmt.Sprintln(v...)
	a.WriteStr(msg)
}

func (a *Adapter) Printf(format string, v ...interface{}) {
	msg := fmt.Sprintf(format, v...)
	a.WriteStr(msg)
}

func parseLevel(levelStr string) (zerolog.Level, error) {
	switch strings.ToLower(levelStr) {
	case "debug":
		return zerolog.DebugLevel, nil
	case "info":
		return zerolog.InfoLevel, nil
	case "warn", "warning":
		return zerolog.WarnLevel, nil
	case "error":
		return zerolog.ErrorLevel, nil
	case "fatal":
		return zerolog.FatalLevel, nil
	default:
		return 0, fmt.Errorf("invalid log level: %s", levelStr)
	}
}
