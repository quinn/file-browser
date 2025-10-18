package server

import (
	"errors"
	"os"

	"github.com/labstack/echo/v4"
)

func (s *Server) downloadHandler(c echo.Context) error {
	// Get validated path from middleware
	absPath := c.Get("absPath").(string)
	info := c.Get("info").(os.FileInfo)

	if info.IsDir() {
		return errors.New("cannot download directory")
	}

	return c.File(absPath)
}
