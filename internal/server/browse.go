package server

import (
	"errors"
	"fmt"
	"os"

	"github.com/labstack/echo/v4"
	"quinn.io/file-browser/internal/repo"
	"quinn.io/file-browser/internal/views/pages"
)

func (s *Server) browseHandler(c echo.Context) error {
	// Get validated paths from middleware
	absPath := c.Get("absPath").(string)
	requestedPath := c.Get("requestedPath").(string)

	info, err := os.Stat(absPath)
	if err != nil {
		return fmt.Errorf("failed to stat path: %w", err)
	}

	if !info.IsDir() {
		return errors.New("not a directory")
	}

	// Get directory entries with EXIF data and queued actions from repo layer
	fileEntries, err := repo.GetDirectoryEntries(absPath, requestedPath, s.db)
	if err != nil {
		return fmt.Errorf("failed to get directory entries: %w", err)
	}

	return pages.Browse(requestedPath, fileEntries).Render(c.Response().Writer)
}
