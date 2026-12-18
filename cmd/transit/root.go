package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"

	"github.com/kafuumi/transit/internal/app"
	"github.com/kafuumi/transit/internal/configs"
	"github.com/urfave/cli/v3"
)

func commandRoot() *cli.Command {
	return &cli.Command{
		Name:        appName,
		Usage:       "",
		UsageText:   "",
		Description: "",
		Flags:       flagsRoot(),
		Before:      actionOnBefore(),
		Action:      actionRoot(),
	}
}

func flagsRoot() []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{
			Name:        "config",
			DefaultText: defaultConfigFile,
			Usage:       "",
			Destination: &appCtx.flags.configFile,
			Aliases:     []string{"c"},
		},
	}
}

type logFileWriter struct {
	*bufio.Writer
	rawFile *os.File
}

func (l *logFileWriter) Close() error {
	l.Flush()
	return l.rawFile.Close()
}

func setApplicationLogger() {
	cfgLog := &appCtx.config.Log
	var output io.WriteCloser
	switch cfgLog.Output {
	case configs.LogOutputFile:
		if cfgLog.FileName == "" {
			cfgLog.FileName = appName + ".log"
		}
		outFile, err := os.OpenFile(cfgLog.FileName, os.O_RDWR|os.O_APPEND|os.O_CREATE, 0666)
		if err != nil {
			slog.Error("can not open log file", slog.String("file", cfgLog.FileName), slog.Any("err", err))
			log.Fatal(err)
		}
		bufW := bufio.NewWriter(outFile)
		output = &logFileWriter{
			Writer:  bufW,
			rawFile: outFile,
		}
	case configs.LogOutputStdout:
		output = os.Stdout
	case configs.LogOutputStderr:
		output = os.Stderr
	}
	appCtx.logger = slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{
		AddSource: true,
		Level:     cfgLog.Level,
	}))
	slog.SetDefault(appCtx.logger)
	appCtx.logWriter = output
}

func actionOnBefore() cli.BeforeFunc {
	return func(ctx context.Context, c *cli.Command) (context.Context, error) {
		appCtx.setDefaultFlags()
		configFile := appCtx.flags.configFile
		slog.Debug("parse app flags", slog.String("raw", fmt.Sprintf("%+v", configFile)))
		cfgFile, err := os.Open(configFile)
		if err != nil {
			slog.Error("open config file fail", slog.String("file", configFile), slog.Any("err", err))
			return ctx, err
		}
		defer cfgFile.Close()
		cfgReader := bufio.NewReader(cfgFile)
		appCtx.config, err = configs.Parse(cfgReader)
		if err != nil {
			slog.Error("parse config fail", slog.String("file", configFile), slog.Any("err", err))
			return ctx, err
		}
		slog.Debug("parse application config success", slog.String("config", fmt.Sprintf("%#v", appCtx.config)))
		setApplicationLogger()
		return ctx, nil
	}
}

func actionRoot() cli.ActionFunc {
	return func(ctx context.Context, c *cli.Command) error {
		instance := app.Create(appCtx.config.Listen,
			app.WithLogger(appCtx.logger))
		return instance.Start(ctx)
	}
}
