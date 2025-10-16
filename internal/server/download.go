package server

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/labstack/echo/v4"
)

func (s *Server) downloadHandler(c echo.Context) error {
	requestedPath := strings.TrimPrefix(c.Request().URL.Path, "/download")
	fullPath := filepath.Join(s.rootPath, requestedPath)

	// Security check: ensure the path is within rootPath
	absPath, err := filepath.Abs(fullPath)
	if err != nil || !strings.HasPrefix(absPath, s.rootPath) {
		return c.String(http.StatusForbidden, "Access denied")
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return c.String(http.StatusNotFound, "File not found")
	}

	if info.IsDir() {
		return c.String(http.StatusBadRequest, "Cannot download directory")
	}

	return c.File(absPath)
}
