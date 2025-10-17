package repo

import (
	"os"
	"path/filepath"
	"strings"

	"quinn.io/file-browser/internal/models"
	"quinn.io/file-browser/internal/repo/metadata"
)

// GetDirectoryEntries reads a directory and prepares FileEntry structs with EXIF data
func GetDirectoryEntries(absolutePath, relativePath string) ([]models.FileEntry, error) {
	entries, err := os.ReadDir(absolutePath)
	if err != nil {
		return nil, err
	}

	fileEntries := make([]models.FileEntry, 0, len(entries))
	for _, entry := range entries {
		itemPath := filepath.Join(relativePath, entry.Name())
		absItemPath := filepath.Join(absolutePath, entry.Name())

		fileEntry := models.FileEntry{
			Entry: entry,
			Path:  itemPath,
		}

		// Extract EXIF data for supported image files
		if !entry.IsDir() && isImageFile(entry.Name()) && isExifSupported(entry.Name()) {
			if exifData, err := metadata.ExtractExif(absItemPath); err == nil {
				fileEntry.ExifData = exifData
			}
		}

		fileEntries = append(fileEntries, fileEntry)
	}

	return fileEntries, nil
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
