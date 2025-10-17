package server

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/labstack/echo/v4"
	"quinn.io/file-browser/internal/models"
	"quinn.io/file-browser/internal/repo/metadata"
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

	entries, err := os.ReadDir(absPath)
	if err != nil {
		return c.String(http.StatusInternalServerError, "Error reading directory")
	}

	// Process entries and extract EXIF data for supported files
	fileEntries := make([]models.FileEntry, 0, len(entries))
	for _, entry := range entries {
		itemPath := filepath.Join(requestedPath, entry.Name())
		absItemPath := filepath.Join(absPath, entry.Name())

		fileEntry := models.FileEntry{
			Entry:        entry,
			Path:         itemPath,
			AbsolutePath: absItemPath,
		}

		// Extract EXIF data for supported image files
		if !entry.IsDir() && isImageFile(entry.Name()) && isExifSupported(entry.Name()) {
			if exifData, err := metadata.ExtractExif(absItemPath); err == nil {
				fileEntry.ExifData = exifData
			}
		}

		fileEntries = append(fileEntries, fileEntry)
	}

	page := pages.Browse(requestedPath, fileEntries)
	var buf bytes.Buffer
	_ = page.Render(&buf)
	return c.HTML(http.StatusOK, buf.String())
}

// isImageFile checks if a file is an image based on its extension
func isImageFile(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp", ".psd", ".svg", ".pdf", ".ai", ".crw":
		return true
	default:
		return false
	}
}

// isExifSupported checks if the file format supports EXIF metadata
func isExifSupported(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	// EXIF is in JPEG, TIFF-based formats, and RAW formats
	switch ext {
	case ".jpg", ".jpeg", ".tif", ".tiff", ".crw":
		return true
	default:
		return false
	}
}
