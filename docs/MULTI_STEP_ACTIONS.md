# Multi-Step Actions

The file browser supports a flexible multi-step action system that allows you to define complex file operations with filtering, templating, and various commands.

## Overview

Each action consists of three main components:

1. **Filters** - Define which files/folders the action applies to using glob patterns
2. **Template** - For move/copy operations, define the destination path using Go text templates
3. **Command** - Define the operation to perform (move, copy, or delete)

## Database Schema

### Action
Core action metadata:
- `code` - Unique identifier (primary key)
- `name` - Display name
- `description` - Description of what the action does
- `icon` - Optional emoji/icon
- `enabled` - Whether the action is active
- `order` - Display order in UI

### ActionFilter
Define which files match the action:
- `action_code` - Reference to parent action
- `glob` - Glob pattern (e.g., `*.jpg`, `*.png`)
- `kind` - Either `"include"` or `"exclude"`
- `order` - Order in which filters are evaluated

**Filter Logic:**
- Filters are evaluated in order
- Default behavior: if no filters, include all files
- Each matching filter updates the include/exclude state
- Final state determines if file is processed

### ActionCommand
Define what operation to perform:
- `action_code` - Reference to parent action
- `kind` - Operation type: `"move"`, `"copy"`, or `"delete"`
- `template` - Go text template for move/copy destination path

## Template System

Templates use Go's `text/template` syntax with the `FileMetadata` struct as input.

### Available Template Data

**TemplateData fields:**
```go
{
    OriginalPath string       // Full original path
    OriginalName string       // Original filename
    BaseName     string       // Filename without extension
    Extension    string       // File extension (including dot)
    ParentDir    string       // Parent directory name
    Metadata     *FileMetadata // Image/video metadata
    Year         int          // Year from DateTaken (0 if not available)
    Month        int          // Month from DateTaken (0 if not available)
    Day          int          // Day from DateTaken (0 if not available)
}
```

**FileMetadata fields:**
```go
{
    // Common fields
    DateTaken    *time.Time
    Width        int
    Height       int
    
    // Image-specific
    CameraMake   string
    CameraModel  string
    FocalLength  string
    FNumber      string
    ISO          string
    ExposureTime string
    Flash        string
    Orientation  string
    Latitude     *float64
    Longitude    *float64
    Lens         string
    
    // Video-specific
    Duration     *time.Duration
}
```

### Template Helper Functions

- `formatDate` - Format a time pointer: `{{ formatDate .Metadata.DateTaken "2006-01-02" }}`
- `hasMetadata` - Check if metadata exists: `{{ if hasMetadata .Metadata }}`
- `hasDateTaken` - Check if date exists: `{{ if hasDateTaken .Metadata }}`
- `trimPrefix` - Remove prefix from string: `{{ trimPrefix .Extension "." }}`
- `trimSuffix` - Remove suffix from string: `{{ trimSuffix .BaseName "_edited" }}`

### Template Examples

**Organize by year/month:**
```
{{ if .Metadata.DateTaken }}{{ .Year }}/{{ printf "%02d" .Month }}/{{ .OriginalName }}{{ else }}unsorted/{{ .OriginalName }}{{ end }}
```

**Add date prefix to filename:**
```
{{ if .Metadata.DateTaken }}{{ formatDate .Metadata.DateTaken "2006-01-02" }}_{{ .OriginalName }}{{ else }}{{ .OriginalName }}{{ end }}
```

**Organize by camera model:**
```
{{ if .Metadata.CameraModel }}{{ .Metadata.CameraModel }}/{{ .OriginalName }}{{ else }}unknown_camera/{{ .OriginalName }}{{ end }}
```

**Organize by file extension:**
```
{{ if .Extension }}{{ trimPrefix .Extension "." }}_files/{{ .OriginalName }}{{ else }}no_extension/{{ .OriginalName }}{{ end }}
```

## Example Use Cases

### 1. Organize Photos by Date
**Use Case:** Organize photos into `YYYY/MM/` folder structure based on EXIF date.

**Configuration:**
- **Filters:** Include `*.jpg`, `*.jpeg`, `*.png`, `*.heic`
- **Command:** `move`
- **Template:** `{{ if .Metadata.DateTaken }}{{ .Year }}/{{ printf "%02d" .Month }}/{{ .OriginalName }}{{ else }}unsorted/{{ .OriginalName }}{{ end }}`

### 2. Delete Temporary Files
**Use Case:** Remove system temporary files.

**Configuration:**
- **Filters:** Include `*.tmp`, `*.temp`, `.DS_Store`, `Thumbs.db`
- **Command:** `delete`
- **Template:** (not used for delete)

### 3. Organize by Camera
**Use Case:** Group photos by camera model for comparison.

**Configuration:**
- **Filters:** Include `*.jpg`, `*.jpeg`, `*.png`
- **Command:** `move`
- **Template:** `{{ if .Metadata.CameraModel }}{{ .Metadata.CameraModel }}/{{ .OriginalName }}{{ else }}unknown_camera/{{ .OriginalName }}{{ end }}`

### 4. Flatten Directory
**Use Case:** Move all nested files to root directory.

**Configuration:**
- **Filters:** Include `*.*`
- **Command:** `move`
- **Template:** `{{ .OriginalName }}`

## API Usage

### Seed Example Actions
```go
// Seed the database with example actions
if err := db.SeedExampleActions(); err != nil {
    log.Fatal(err)
}
```

### Create Custom Action
```go
// Create action
action := &models.Action{
    Code:        "my_action",
    Name:        "My Custom Action",
    Description: "Description of action",
    Icon:        "🎯",
    Enabled:     true,
    Order:       1,
}
db.CreateAction(action)

// Add filters
filter1 := &models.ActionFilter{
    ActionCode: "my_action",
    Glob:       "*.jpg",
    Kind:       "include",
    Order:      1,
}
db.CreateActionFilter(filter1)

// Add command
command := &models.ActionCommand{
    ActionCode: "my_action",
    Kind:       "move",
    Template:   "organized/{{ .OriginalName }}",
}
db.CreateActionCommand(command)
```

### Get Action with Configuration
```go
action, filters, command, err := db.GetActionWithConfig("my_action")
if err != nil {
    log.Fatal(err)
}
```

### Execute Action on File
```go
// Check if file matches filters
if models.MatchesFilters(filters, filePath, isDir) {
    // Execute command
    newPath, err := command.ExecuteCommand(filePath, fileMetadata)
    if err != nil {
        log.Fatal(err)
    }
    
    // newPath will be:
    // - Empty string for delete operations
    // - New destination path for move/copy operations
}
```

## Notes

- Filters are evaluated in order specified by the `order` field
- Templates must be valid Go text templates
- For delete operations, the template is ignored
- File metadata (EXIF, etc.) must be extracted separately before executing templates
- Actions can be enabled/disabled without deleting them
- The system supports both files and directories
