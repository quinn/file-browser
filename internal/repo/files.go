package repo

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"quinn.io/file-browser/internal/config"
	"quinn.io/file-browser/internal/models"
	"quinn.io/file-browser/internal/repo/db"
	"quinn.io/file-browser/internal/repo/metadata"
)

// GetDirectoryEntries reads a directory and prepares FileEntry structs with EXIF data
func GetDirectoryEntries(absolutePath, relativePath string, db *db.DB, page, perPage int) (*models.FilePage, error) {
	if strings.HasPrefix(relativePath, "/") {
		return nil, fmt.Errorf("relative path must not start with /")
	}

	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 50 // Default items per page
	}

	entries, err := os.ReadDir(absolutePath)
	if err != nil {
		return nil, err
	}

	// Sort entries: directories first (alphabetically), then files (alphabetically)
	sortedEntries := make([]os.DirEntry, len(entries))
	copy(sortedEntries, entries)

	// Separate directories and files
	var dirs, files []os.DirEntry
	for _, entry := range sortedEntries {
		if entry.IsDir() {
			dirs = append(dirs, entry)
		} else {
			files = append(files, entry)
		}
	}

	// Combine: dirs first, then files (both already alphabetically sorted from ReadDir)
	sortedEntries = append(dirs, files...)

	// Apply file stacking logic
	stackConfig := config.DefaultFileStackConfig()
	sortedEntries, stackMap := applyFileStacking(sortedEntries, stackConfig)

	// Calculate pagination
	totalCount := int64(len(sortedEntries))
	totalPages := int((totalCount + int64(perPage) - 1) / int64(perPage))

	// Calculate start and end indices for pagination
	start := (page - 1) * perPage
	end := start + perPage

	if start > len(sortedEntries) {
		start = len(sortedEntries)
	}
	if end > len(sortedEntries) {
		end = len(sortedEntries)
	}

	// Get only the entries for this page
	pageEntries := sortedEntries[start:end]

	// Now process metadata only for the entries we're displaying
	fileEntries := make([]models.FileEntry, 0, len(pageEntries))
	for _, entry := range pageEntries {
		itemPath := filepath.Join(relativePath, entry.Name())
		absItemPath := filepath.Join(absolutePath, entry.Name())

		fileEntry := models.FileEntry{
			Entry: entry,
			Path:  itemPath,
		}

		// Add stacked files to this entry if any
		if stackedFiles, exists := stackMap[entry.Name()]; exists {
			for _, stackedFile := range stackedFiles {
				stackedPath := filepath.Join(relativePath, stackedFile.Name())
				fileEntry.StackedFiles = append(fileEntry.StackedFiles, models.StackedFile{
					Name: stackedFile.Name(),
					Path: stackedPath,
				})
			}
		}

		// Extract metadata for supported files
		if !entry.IsDir() {
			ext := strings.ToLower(filepath.Ext(entry.Name()))
			switch ext {
			case ".crw":
				// Use libraw for CRW files
				if crwData, err := metadata.ExtractCRW(absItemPath); err == nil {
					fileEntry.Metadata = crwData
				}
			case ".mp4", ".mov":
				// Extract video metadata
				if videoData, err := metadata.ExtractVideoMetadata(absItemPath); err == nil {
					fileEntry.Metadata = videoData
				}
			case ".heic":
				// Use exiftool for HEIC files
				if heicData, err := metadata.ExtractHEIC(absItemPath); err == nil {
					fileEntry.Metadata = heicData
				}
			default:
				// Use standard EXIF extraction for images that support it
				if isExifSupported(entry.Name()) {
					if exifData, err := metadata.ExtractExif(absItemPath); err == nil {
						fileEntry.Metadata = exifData
					}
				}
			}
		}

		action, err := db.GetActionForPath(itemPath)
		if err != nil {
			return nil, fmt.Errorf("failed to get action for %s: %w", itemPath, err)
		}
		fileEntry.Action = action

		fileEntries = append(fileEntries, fileEntry)
	}

	return &models.FilePage{
		Entries: fileEntries,
		PaginationInfo: models.PaginationInfo{
			CurrentPage:  page,
			TotalPages:   totalPages,
			TotalCount:   totalCount,
			ItemsPerPage: perPage,
			ItemsShown:   len(fileEntries),
		},
	}, nil
}

// isExifSupported checks if the file format supports standard EXIF metadata
func isExifSupported(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	// EXIF is in JPEG and TIFF formats (CRW and HEIC are handled separately)
	switch ext {
	case ".jpg", ".jpeg", ".tif", ".tiff":
		return true
	default:
		return false
	}
}

// applyFileStacking groups files based on stacking configuration
// Returns filtered entries (without stacked files) and a map of base filename -> stacked files
func applyFileStacking(entries []os.DirEntry, config *config.FileStackConfig) ([]os.DirEntry, map[string][]os.DirEntry) {
	// Map to track which files should be stacked with which base files
	// Key: base filename (without extension), Value: list of stackable files
	potentialStacks := make(map[string][]os.DirEntry)
	
	// Map to track base files by their name without extension
	baseFiles := make(map[string]os.DirEntry)
	
	// Set to track files that should be hidden (stacked)
	filesToHide := make(map[string]bool)
	
	// First pass: identify stackable files and their potential base files
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		
		if config.ShouldStack(entry.Name()) {
			// This file should be stacked, find its base name
			baseName := getBaseNameWithoutExt(entry.Name())
			potentialStacks[baseName] = append(potentialStacks[baseName], entry)
			filesToHide[entry.Name()] = true
		} else {
			// Track as a potential base file
			baseName := getBaseNameWithoutExt(entry.Name())
			baseFiles[baseName] = entry
		}
	}
	
	// Create the result map: actual filename -> stacked files
	stackMap := make(map[string][]os.DirEntry)
	
	// Match stackable files with their base files
	for baseName, stackableFiles := range potentialStacks {
		if baseFile, exists := baseFiles[baseName]; exists {
			// Found a matching base file
			stackMap[baseFile.Name()] = stackableFiles
		} else {
			// No base file found, don't hide these files
			for _, file := range stackableFiles {
				delete(filesToHide, file.Name())
			}
		}
	}
	
	// Filter out stacked files from the main list
	filteredEntries := make([]os.DirEntry, 0, len(entries))
	for _, entry := range entries {
		if !filesToHide[entry.Name()] {
			filteredEntries = append(filteredEntries, entry)
		}
	}
	
	return filteredEntries, stackMap
}

// getBaseNameWithoutExt returns the filename without its extension
func getBaseNameWithoutExt(filename string) string {
	ext := filepath.Ext(filename)
	if ext != "" {
		return filename[:len(filename)-len(ext)]
	}
	return filename
}
