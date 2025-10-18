package server

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/labstack/echo/v4"
)

// pathSecurityMiddleware ensures that the requested path is within the root directory
func (s *Server) pathSecurityMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		// Get the wildcard path parameter
		requestedPath := c.Param("*")

		fullPath := filepath.Join(s.rootPath, requestedPath)

		// Security check: ensure the path is within rootPath
		absPath, err := filepath.Abs(fullPath)
		if err != nil {
			return fmt.Errorf("failed to get absolute path: %w", err)
		}

		if !strings.HasPrefix(absPath, s.rootPath) {
			return echo.NewHTTPError(403, "Access denied")
		}

		info, err := os.Stat(absPath)
		if err != nil {
			return fmt.Errorf("failed to stat file: %w", err)
		}

		// Store the validated absolute path in context for handlers to use
		c.Set("absPath", absPath)
		c.Set("requestedPath", requestedPath)
		c.Set("info", info)

		return next(c)
	}
}
