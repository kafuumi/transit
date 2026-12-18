package main

import (
	"context"
	"io"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/kafuumi/transit/internal/configs"
)

const (
	appName           = "transit"
	defaultConfigFile = "config.toml"
)

var (
	appCtx = &ApplicationContext{
		config: &configs.Config{},
	}
)

type ApplicationContext struct {
	config    *configs.Config
	logWriter io.WriteCloser
	logger    *slog.Logger
	flags     struct {
		configFile string
	}
}

func (a *ApplicationContext) setDefaultFlags() {
	f := &a.flags
	if f.configFile == "" {
		f.configFile = defaultConfigFile
	}
}

func main() {
	cliLogger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelDebug,
	}))
	slog.SetDefault(cliLogger)
	exitCtx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer func() {
		cancel()
		if appCtx.logWriter != nil {
			appCtx.logWriter.Close()
		}
	}()

	cmd := commandRoot()
	if err := cmd.Run(exitCtx, os.Args); err != nil {
		log.Fatal(err)
		return
	}
}
