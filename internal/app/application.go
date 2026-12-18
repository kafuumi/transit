package app

import (
	"context"
	"errors"
	"log/slog"
	"net"

	"github.com/kafuumi/transit/internal/storage"
	"github.com/kafuumi/transit/internal/storage/mem"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

type AppInstance struct {
	listen string
	tls    struct {
		Enable            bool
		certFile, keyFile string
	}

	storage storage.Storage
	logger  *slog.Logger
	handler *echo.Echo
}

type AppOption func(*AppInstance)

func WithLogger(l *slog.Logger) AppOption {
	return func(a *AppInstance) {
		a.logger = l
	}
}

func WithTLS(certFile, keyFile string) AppOption {
	return func(a *AppInstance) {
		a.tls.Enable = (certFile != "") && (keyFile != "")
		a.tls.certFile = certFile
		a.tls.keyFile = keyFile
	}
}

func Create(listen string, opts ...AppOption) *AppInstance {
	app := &AppInstance{
		listen:  listen,
		handler: echo.New(),
		storage: mem.New(16 * 1024 * 1024),
	}
	for _, opt := range opts {
		opt(app)
	}
	app.handler.Logger = app.logger
	app.setupMiddleware()
	app.setupRouter()
	return app
}

func (a *AppInstance) setupMiddleware() {
	router := a.handler
	router.Pre(middleware.AddTrailingSlash())
	router.Use(middleware.RequestLogger(),
		middleware.Recover())
}

func (a *AppInstance) setupRouter() {
	router := a.handler
	{
		stashRouter := router.Group("/stash")
		stashRouter.GET("/all/", a.handlerStashAll())
		stashRouter.GET("/:name/", a.handlerStashGet())
		stashRouter.POST("/", a.handlerStashPost())
	}
}

func (a *AppInstance) Start(ctx context.Context) error {
	sc := echo.StartConfig{
		Address:    a.listen,
		HideBanner: false,
	}
	var err error
	if a.tls.Enable {
		err = sc.StartTLS(ctx, a.handler, a.tls.certFile, a.tls.keyFile)
	} else {
		err = sc.Start(ctx, a.handler)
	}
	if errors.Is(err, net.ErrClosed) {
		return nil
	}
	return err
}
