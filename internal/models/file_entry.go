package models

import (
	"os"
)

// FileEntry holds file information along with optional EXIF metadata
type FileEntry struct {
	Entry    os.DirEntry
	Path     string // Relative path for URLs
	ExifData *ImageMetadata
	Action   *QueuedAction // Queued action for this file/folder (if any)
}
