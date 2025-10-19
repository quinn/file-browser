package models

import (
	"os"
)

// FileEntry holds file information along with optional metadata
type FileEntry struct {
	Entry        os.DirEntry
	Path         string        // Relative path for URLs
	Metadata     *FileMetadata // File metadata (EXIF for images, video metadata for videos, etc.)
	Action       *QueuedAction // Queued action for this file/folder (if any)
	StackedFiles []StackedFile // Files stacked with this file (e.g., .AAE sidecar files)
}

// StackedFile represents a file that is stacked with another file
type StackedFile struct {
	Name string // Filename of the stacked file
	Path string // Relative path for URLs
}
