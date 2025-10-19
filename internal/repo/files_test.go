package repo

import (
	"io/fs"
	"testing"

	"quinn.io/file-browser/internal/config"
)

// mockDirEntry implements os.DirEntry for testing
type mockDirEntry struct {
	name  string
	isDir bool
}

func (m mockDirEntry) Name() string               { return m.name }
func (m mockDirEntry) IsDir() bool                { return m.isDir }
func (m mockDirEntry) Type() fs.FileMode          { return 0 }
func (m mockDirEntry) Info() (fs.FileInfo, error) { return nil, nil }

func TestApplyFileStacking(t *testing.T) {
	tests := []struct {
		name           string
		entries        []mockDirEntry
		expectedFiles  []string // Files that should remain visible
		expectedStacks map[string][]string // Base file -> stacked files
	}{
		{
			name: "AAE file stacked with JPEG",
			entries: []mockDirEntry{
				{name: "photo.jpg", isDir: false},
				{name: "photo.AAE", isDir: false},
			},
			expectedFiles: []string{"photo.jpg"},
			expectedStacks: map[string][]string{
				"photo.jpg": {"photo.AAE"},
			},
		},
		{
			name: "Multiple AAE files with different base files",
			entries: []mockDirEntry{
				{name: "photo1.jpg", isDir: false},
				{name: "photo1.AAE", isDir: false},
				{name: "photo2.png", isDir: false},
				{name: "photo2.AAE", isDir: false},
			},
			expectedFiles: []string{"photo1.jpg", "photo2.png"},
			expectedStacks: map[string][]string{
				"photo1.jpg": {"photo1.AAE"},
				"photo2.png": {"photo2.AAE"},
			},
		},
		{
			name: "AAE file without base file remains visible",
			entries: []mockDirEntry{
				{name: "photo.AAE", isDir: false},
				{name: "document.pdf", isDir: false},
			},
			expectedFiles: []string{"photo.AAE", "document.pdf"},
			expectedStacks: map[string][]string{},
		},
		{
			name: "Directories are never stacked",
			entries: []mockDirEntry{
				{name: "folder", isDir: true},
				{name: "photo.jpg", isDir: false},
				{name: "photo.AAE", isDir: false},
			},
			expectedFiles: []string{"folder", "photo.jpg"},
			expectedStacks: map[string][]string{
				"photo.jpg": {"photo.AAE"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Convert mockDirEntry to []os.DirEntry
			entries := make([]fs.DirEntry, len(tt.entries))
			for i, e := range tt.entries {
				entries[i] = e
			}

			config := config.DefaultFileStackConfig()
			filteredEntries, stackMap := applyFileStacking(entries, config)

			// Check filtered entries
			if len(filteredEntries) != len(tt.expectedFiles) {
				t.Errorf("Expected %d files, got %d", len(tt.expectedFiles), len(filteredEntries))
			}

			for i, expected := range tt.expectedFiles {
				if i >= len(filteredEntries) {
					break
				}
				if filteredEntries[i].Name() != expected {
					t.Errorf("Expected file %s at position %d, got %s", expected, i, filteredEntries[i].Name())
				}
			}

			// Check stack map
			if len(stackMap) != len(tt.expectedStacks) {
				t.Errorf("Expected %d stacks, got %d", len(tt.expectedStacks), len(stackMap))
			}

			for baseFile, expectedStackedFiles := range tt.expectedStacks {
				actualStackedFiles, exists := stackMap[baseFile]
				if !exists {
					t.Errorf("Expected stack for %s not found", baseFile)
					continue
				}

				if len(actualStackedFiles) != len(expectedStackedFiles) {
					t.Errorf("Expected %d stacked files for %s, got %d", len(expectedStackedFiles), baseFile, len(actualStackedFiles))
					continue
				}

				for i, expected := range expectedStackedFiles {
					if actualStackedFiles[i].Name() != expected {
						t.Errorf("Expected stacked file %s for %s, got %s", expected, baseFile, actualStackedFiles[i].Name())
					}
				}
			}
		})
	}
}

func TestGetBaseNameWithoutExt(t *testing.T) {
	tests := []struct {
		filename string
		expected string
	}{
		{"photo.jpg", "photo"},
		{"photo.AAE", "photo"},
		{"document.pdf", "document"},
		{"file.with.dots.txt", "file.with.dots"},
		{"noextension", "noextension"},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			result := getBaseNameWithoutExt(tt.filename)
			if result != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, result)
			}
		})
	}
}
