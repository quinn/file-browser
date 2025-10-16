package server

import (
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/labstack/echo/v4"
	"golang.org/x/image/draw"
)

const thumbnailSize = 150

func (s *Server) previewHandler(c echo.Context) error {
	requestedPath := c.QueryParam("path")
	if requestedPath == "" {
		return c.String(http.StatusBadRequest, "Missing path parameter")
	}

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
		return c.String(http.StatusBadRequest, "Cannot preview directory")
	}

	// Check if file is an image
	ext := strings.ToLower(filepath.Ext(absPath))
	if !isImageExtension(ext) {
		return c.String(http.StatusBadRequest, "File is not an image")
	}

	// Open and decode image
	file, err := os.Open(absPath)
	if err != nil {
		return c.String(http.StatusInternalServerError, "Error opening file")
	}
	defer file.Close()

	img, format, err := image.Decode(file)
	if err != nil {
		return c.String(http.StatusInternalServerError, "Error decoding image")
	}

	// Generate thumbnail
	thumbnail := createThumbnail(img, thumbnailSize)

	// Set content type based on original format
	contentType := "image/jpeg"
	if format == "png" {
		contentType = "image/png"
	} else if format == "gif" {
		contentType = "image/gif"
	}

	c.Response().Header().Set("Content-Type", contentType)
	// Cache for 1 year with immutable flag - browser will not revalidate
	c.Response().Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	c.Response().WriteHeader(http.StatusOK)

	// Encode and send thumbnail
	switch format {
	case "png":
		return png.Encode(c.Response().Writer, thumbnail)
	case "gif":
		return gif.Encode(c.Response().Writer, thumbnail, nil)
	default:
		return jpeg.Encode(c.Response().Writer, thumbnail, &jpeg.Options{Quality: 85})
	}
}

func isImageExtension(ext string) bool {
	imageExtensions := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".gif":  true,
		".webp": true,
	}
	return imageExtensions[ext]
}

func createThumbnail(img image.Image, maxSize int) image.Image {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Calculate new dimensions maintaining aspect ratio
	var newWidth, newHeight int
	if width > height {
		newWidth = maxSize
		newHeight = (height * maxSize) / width
	} else {
		newHeight = maxSize
		newWidth = (width * maxSize) / height
	}

	// Create thumbnail
	thumbnail := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))
	draw.CatmullRom.Scale(thumbnail, thumbnail.Bounds(), img, bounds, draw.Over, nil)

	return thumbnail
}
