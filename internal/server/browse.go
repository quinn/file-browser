package server

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/labstack/echo/v4"
	"quinn.io/file-browser/internal/repo"
	"quinn.io/file-browser/internal/views/pages"
)

func (s *Server) browseHandler(c echo.Context) error {
	requestedPath := strings.TrimPrefix(c.Request().URL.Path, "/browse")
	if requestedPath == "" || requestedPath == "/" {
		requestedPath = "/"
	}

	fullPath := filepath.Join(s.rootPath, requestedPath)

	// Security check: ensure the path is within rootPath
	absPath, err := filepath.Abs(fullPath)
	if err != nil || !strings.HasPrefix(absPath, s.rootPath) {
		return c.String(http.StatusForbidden, "Access denied")
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return c.String(http.StatusNotFound, "Path not found")
	}

	if !info.IsDir() {
		return c.String(http.StatusBadRequest, "Not a directory")
	}

	// Get directory entries with EXIF data and queued actions from repo layer
	fileEntries, err := repo.GetDirectoryEntries(absPath, requestedPath, s.db)
	if err != nil {
		return c.String(http.StatusInternalServerError, "Error reading directory")
	}

	page := pages.Browse(requestedPath, fileEntries)
	var buf bytes.Buffer
	_ = page.Render(&buf)
	return c.HTML(http.StatusOK, buf.String())
}
