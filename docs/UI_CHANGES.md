# Action Configuration UI

## Overview

Added a complete UI for configuring multi-step actions with filters and commands.

## New Pages

### Action Configuration Page
**Route:** `/actions/configure/:code`

Displays a detailed configuration interface for each action with three main sections:

1. **Basic Information** - Shows action metadata (name, description, code)
2. **Filters Section** - Configure glob patterns to filter files
3. **Command Section** - Configure the operation (move/copy/delete) and template

## Features

### Filters Management
- **Add filters** with glob patterns (e.g., `*.jpg`, `*.png`)
- **Include/exclude** filter types
- **Order** field to control filter evaluation order
- **Delete filters** individually
- Visual indicators for include (green) vs exclude (red) filters
- Empty state message when no filters configured

### Command Configuration
- **Operation selector** - choose move, copy, or delete
- **Template editor** - multiline textarea for Go templates
- Dynamic template field visibility (hides when operation is delete)
- Help text with available template variables
- Success/error feedback on save

### UI Enhancements
- **Configure button** on each action row in management page
- URL encoding for glob patterns in delete requests
- HTMX integration for dynamic updates
- Toast notifications for all CRUD operations
- Responsive design with Catppuccin theme styling

## API Endpoints

| Method | Route | Description |
|--------|-------|-------------|
| GET | `/actions/configure/:code` | View action configuration |
| POST | `/api/actions/:code/filters` | Add a filter |
| DELETE | `/api/actions/:code/filters/:glob` | Delete a filter |
| POST | `/api/actions/:code/command` | Save/update command |

## Template Variables

Available in the template editor:

```
.OriginalPath   - Full file path
.OriginalName   - Filename with extension
.BaseName       - Filename without extension
.Extension      - File extension (including dot)
.ParentDir      - Parent directory name
.Year, .Month, .Day - From metadata DateTaken
.Metadata.*     - All FileMetadata fields
```

## Helper Functions

- `formatDate` - Format time values
- `hasMetadata` - Check metadata existence
- `hasDateTaken` - Check date field
- `trimPrefix` - Remove string prefix
- `trimSuffix` - Remove string suffix

## Example Templates

**Organize by date:**
```
{{ if .Metadata.DateTaken }}{{ .Year }}/{{ printf "%02d" .Month }}/{{ .OriginalName }}{{ else }}unsorted/{{ .OriginalName }}{{ end }}
```

**Add date prefix:**
```
{{ if .Metadata.DateTaken }}{{ formatDate .Metadata.DateTaken "2006-01-02" }}_{{ .OriginalName }}{{ else }}{{ .OriginalName }}{{ end }}
```

**Organize by extension:**
```
{{ if .Extension }}{{ trimPrefix .Extension "." }}_files/{{ .OriginalName }}{{ else }}no_extension/{{ .OriginalName }}{{ end }}
```

## CSS Classes

New styles added for:
- `.action-config-container` - Main container
- `.config-section` - Section boxes
- `.filters-table` - Filter listing
- `.filter-include` / `.filter-exclude` - Filter type badges
- `.add-filter-form` - Form styling
- `.command-section` - Command configuration
- `.success-message` / `.error-message` - Feedback messages
