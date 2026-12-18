package configs

import (
	"io"
	"log/slog"

	"github.com/BurntSushi/toml"
)

type rawConfig struct {
	Listen string       `toml:"listen"`
	TLS    rawTLSConfig `toml:"tls"`
	Log    rawLogConfig `toml:"log"`
}

type rawTLSConfig struct {
	Enable bool   `toml:"enable"`
	Cert   string `toml:"cert"`
	Key    string `toml:"key"`
}

type rawLogConfig struct {
	Level    string `toml:"level"`
	Output   string `toml:"output"`
	FileName string `toml:"file_name"`
}

const (
	logLevelDebug = "debug"
	logLevelInfo  = "info"
	logLevelWarn  = "warn"
	logLevelError = "error"
)

const (
	LogOutputStdout = "stdout"
	LogOutputStderr = "stderr"
	LogOutputFile   = "file"
)

type Config struct {
	Listen string
	TLS    TLSConfig
	Log    LogConfig
}

type TLSConfig struct {
	Enable   bool
	CertFile string
	KeyFile  string
}

type LogConfig struct {
	Level    slog.Level
	Output   string
	FileName string
}

func defaultRawConfig() rawConfig {
	return rawConfig{
		Listen: ":8989",
		TLS: rawTLSConfig{
			Enable: false,
		},
		Log: rawLogConfig{
			Level:    logLevelDebug,
			Output:   LogOutputStdout,
			FileName: "",
		},
	}
}

func Parse(r io.Reader) (*Config, error) {
	rawCfg := defaultRawConfig()
	_, err := toml.NewDecoder(r).Decode(&rawCfg)
	if err != nil {
		return nil, err
	}
	cfg := &Config{
		Listen: rawCfg.Listen,
		TLS: TLSConfig{
			Enable:   rawCfg.TLS.Enable,
			CertFile: rawCfg.TLS.Cert,
			KeyFile:  rawCfg.TLS.Key,
		},
		Log: LogConfig{
			Level:    slog.LevelInfo,
			Output:   rawCfg.Log.Output,
			FileName: rawCfg.Log.FileName,
		},
	}
	switch rawCfg.Log.Level {
	case logLevelDebug:
		cfg.Log.Level = slog.LevelDebug
	case logLevelInfo:
		cfg.Log.Level = slog.LevelInfo
	case logLevelWarn:
		cfg.Log.Level = slog.LevelWarn
	case logLevelError:
		cfg.Log.Level = slog.LevelError
	}
	return cfg, nil
}
