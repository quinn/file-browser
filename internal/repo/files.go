package repo

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"quinn.io/file-browser/internal/models"
	"quinn.io/file-browser/internal/repo/metadata"
)

// ActionGetter is an interface for getting queued actions by path
type ActionGetter interface {
	GetActionForPath(path string) (*models.QueuedAction, error)
}

// GetDirectoryEntries reads a directory and prepares FileEntry structs with EXIF data
func GetDirectoryEntries(absolutePath, relativePath string, actionGetter ActionGetter) ([]models.FileEntry, error) {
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

		// Extract metadata for supported image files
		if !entry.IsDir() && isImageFile(entry.Name()) {
			if isCRWFile(entry.Name()) {
				// Use libraw for CRW files
				if crwData, err := metadata.ExtractCRW(absItemPath); err == nil {
					fileEntry.ExifData = crwData
				}
			} else if isExifSupported(entry.Name()) {
				// Use standard EXIF extraction for other formats
				if exifData, err := metadata.ExtractExif(absItemPath); err == nil {
					fileEntry.ExifData = exifData
				}
			}
		}

		// Populate action for this entry (if any)
		if actionGetter != nil {
			action, err := actionGetter.GetActionForPath(itemPath)
			if err != nil {
				return nil, fmt.Errorf("failed to get action for %s: %w", itemPath, err)
			}
			fileEntry.Action = action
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

// isCRWFile checks if the file is a Canon RAW (CRW) file
func isCRWFile(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return ext == ".crw"
}

// isExifSupported checks if the file format supports standard EXIF metadata
func isExifSupported(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	// EXIF is in JPEG and TIFF-based formats (excluding CRW which needs libraw)
	switch ext {
	case ".jpg", ".jpeg", ".tif", ".tiff":
		return true
	default:
		return false
	}
}
