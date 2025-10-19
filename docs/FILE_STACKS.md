# File Stacks Feature

## Overview

The File Stacks feature allows certain files with specific extensions to be grouped together with their "base" files, effectively hiding them from the main file listing while making them accessible through their parent file.

## Use Case

This is particularly useful for managing sidecar files that belong to a primary file. For example:
- **AAE files**: Apple's sidecar files that contain edit information for photos
- Other metadata or derivative files that share the same base name

## How It Works

When a file with a configured stackable extension is found:
1. The system looks for a base file with the same name but different extension
2. If found, the stackable file is hidden from the main listing
3. The stackable file is added to the `StackedFiles` array of the base file
4. If no base file exists, the stackable file remains visible in the listing

## Configuration

The file stacking behavior is configured in `/internal/config/filestacks.go`:

```go
func DefaultFileStackConfig() *FileStackConfig {
	return &FileStackConfig{
		StackableExtensions: map[string]bool{
			".aae": true, // Apple's sidecar files for edits
		},
	}
}
```

### Adding New Stackable Extensions

To add support for additional file extensions:

1. Open `/internal/config/filestacks.go`
2. Add the extension to the `StackableExtensions` map:

```go
func DefaultFileStackConfig() *FileStackConfig {
	return &FileStackConfig{
		StackableExtensions: map[string]bool{
			".aae": true,    // Apple's sidecar files
			".xmp": true,    // Adobe sidecar files
			".thm": true,    // Thumbnail files
			// Add more as needed
		},
	}
}
```

**Note**: Extensions are case-insensitive and should include the leading dot (`.`).

## Example

Given the following files in a directory:
```
photo1.jpg
photo1.AAE
photo2.png
photo2.AAE
video.mp4
```

The file listing will show:
```
photo1.jpg (with photo1.AAE stacked)
photo2.png (with photo2.AAE stacked)
video.mp4
```

The AAE files are hidden from the main view but accessible via the `StackedFiles` field on their respective base files.

## Data Structure

### FileEntry
```go
type FileEntry struct {
    Entry        os.DirEntry
    Path         string
    Metadata     *FileMetadata
    Action       *QueuedAction
    StackedFiles []StackedFile  // New field
}
```

### StackedFile
```go
type StackedFile struct {
    Name string  // Filename of the stacked file
    Path string  // Relative path for URLs
}
```

## Testing

Run the test suite to verify file stacking behavior:

```bash
go test -v ./internal/repo/
```

The test suite includes:
- Basic stacking with AAE files
- Multiple files with different base files
- Orphaned stackable files (no base file)
- Directory handling (never stacked)

## Future Enhancements

Potential improvements to consider:
- Allow configuration via external config file (e.g., YAML, TOML)
- Support for priority-based stacking when multiple base files match
- UI indicators for files with stacked children
- Expand/collapse functionality in the UI
- Support for multi-level stacking
