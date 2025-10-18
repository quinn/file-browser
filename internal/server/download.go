package server

import (
	"errors"
	"fmt"
	"os"

	"github.com/labstack/echo/v4"
)

func (s *Server) downloadHandler(c echo.Context) error {
	// Get validated path from middleware
	absPath := c.Get("absPath").(string)

	info, err := os.Stat(absPath)
	if err != nil {
		return fmt.Errorf("failed to stat file: %w", err)
	}

	if info.IsDir() {
		return errors.New("cannot download directory")
	}

	return c.File(absPath)
}
