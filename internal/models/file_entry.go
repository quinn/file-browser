package models

import (
	"os"

	"quinn.io/file-browser/internal/repo/metadata"
)

// FileEntry holds file information along with optional EXIF metadata
type FileEntry struct {
	Entry        os.DirEntry
	Path         string // Relative path for URLs
	AbsolutePath string // Full filesystem path
	ExifData     *metadata.ImageMetadata
}
