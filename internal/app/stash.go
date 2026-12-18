package app

import (
	"io"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/kafuumi/transit/internal/storage"
	"github.com/labstack/echo/v5"
)

func (a *AppInstance) handlerStashAll() echo.HandlerFunc {
	return func(c *echo.Context) error {

		return nil
	}
}

func (a *AppInstance) handlerStashGet() echo.HandlerFunc {
	storage := a.storage
	return func(c *echo.Context) error {
		name := c.Param("name")
		obj, err := storage.Open(name, nil)
		if err != nil {
			return err
		}
		defer obj.Close()
		return c.Stream(http.StatusOK, "", obj)
	}
}

type stashPostResult struct {
	Result   int    `json:"result"`
	Message  string `json:"message"`
	Id       string `json:"id"`
	Received int64  `json:"received"`
}

func (a *AppInstance) handlerStashPost() echo.HandlerFunc {
	ss := a.storage
	return func(c *echo.Context) error {
		name := uuid.NewString()
		name = strings.ReplaceAll(name, "-", "")
		name = name[:8]
		obj, err := ss.Open(name, &storage.Option{
			Append: true,
		})
		if err != nil {
			return err
		}
		defer obj.Close()
		rn, err := io.Copy(obj, c.Request().Body)
		if err != nil {
			return err
		}
		return c.JSON(http.StatusOK, &stashPostResult{
			Id:       name,
			Received: rn,
		})
	}
}
