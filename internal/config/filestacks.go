package config

import "strings"

// FileStackConfig defines which file extensions should be stacked together
type FileStackConfig struct {
	// StackableExtensions maps extensions that should be stacked to their base file
	// Key: extension to stack (e.g., ".aae")
	// Value: true if this extension should be stacked with files of the same name
	StackableExtensions map[string]bool
}

// DefaultFileStackConfig returns the default file stacking configuration
func DefaultFileStackConfig() *FileStackConfig {
	return &FileStackConfig{
		StackableExtensions: map[string]bool{
			".aae": true, // Apple's sidecar files for edits
		},
	}
}

// ShouldStack determines if a file with the given extension should be stacked
func (c *FileStackConfig) ShouldStack(filename string) bool {
	ext := strings.ToLower(getExtension(filename))
	return c.StackableExtensions[ext]
}

// getExtension returns the file extension including the dot
func getExtension(filename string) string {
	for i := len(filename) - 1; i >= 0 && filename[i] != '/'; i-- {
		if filename[i] == '.' {
			return filename[i:]
		}
	}
	return ""
}
