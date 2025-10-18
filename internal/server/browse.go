package server

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/labstack/echo/v4"
	"quinn.io/file-browser/internal/repo"
	"quinn.io/file-browser/internal/views/pages"
)

func (s *Server) browseHandler(c echo.Context) error {
	// Get validated paths from middleware
	absPath := c.Get("absPath").(string)
	requestedPath := c.Get("requestedPath").(string)
	info := c.Get("info").(os.FileInfo)

	if !info.IsDir() {
		return errors.New("not a directory")
	}

	// Parse page number
	page := 1
	if pageParam := c.QueryParam("page"); pageParam != "" {
		if p, err := strconv.Atoi(pageParam); err == nil && p > 0 {
			page = p
		}
	}

	// Get directory entries with EXIF data and queued actions from repo layer
	filePage, err := repo.GetDirectoryEntries(absPath, requestedPath, s.db, page, 50)
	if err != nil {
		return fmt.Errorf("failed to get directory entries: %w", err)
	}

	return pages.Browse(requestedPath, filePage).Render(c.Response().Writer)
}
