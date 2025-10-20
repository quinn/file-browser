package components

import (
	"fmt"
	"path/filepath"
	"strings"

	g "github.com/maragudk/gomponents"
	. "github.com/maragudk/gomponents/html"
	"quinn.io/file-browser/internal/config"
	"quinn.io/file-browser/internal/models"
)

// FileList renders a list of files and directories
func FileList(currentPath string, entries []models.FileEntry) g.Node {
	var items []g.Node

	// Parent directory link (if not at root)
	if currentPath != "/" && currentPath != "" {
		parentPath := filepath.Dir(currentPath)
		if parentPath == "." || parentPath == "/" {
			parentPath = "/"
		}
		items = append(items, Div(
			Class("file-item directory"),
			A(
				Href("/browse/"+parentPath),
				Span(Class("icon"), g.Text("📁")),
				Span(Class("name"), g.Text("..")),
			),
		))
	}

	// Directories first, then files
	var dirs, files []models.FileEntry
	for _, entry := range entries {
		if entry.Entry.IsDir() {
			dirs = append(dirs, entry)
		} else {
			files = append(files, entry)
		}
	}

	// Render directories
	for _, entry := range dirs {
		items = append(items, DirectoryItem(entry))
	}

	// Render files
	for _, entry := range files {
		items = append(items, FileItem(entry))
	}

	if len(items) == 0 {
		return Div(
			Class("file-list"),
			Div(Class("empty"), g.Text("Empty directory")),
		)
	}

	return Div(
		Class("file-list"),
		g.Group(items),
	)
}

// DirectoryItem renders a single directory item
func DirectoryItem(fileEntry models.FileEntry) g.Node {
	var actionNode g.Node
	if fileEntry.Task != nil {
		actionNode = TaskStatusBadge(fileEntry.Task.Status)
	} else {
		actionNode = ActionSelect(fileEntry.Path, fileEntry.Entry.Name(), true)
	}
	return Div(
		Class("file-item directory"),
		A(
			Href("/browse/"+fileEntry.Path),
			Span(Class("icon"), g.Text("📁")),
			Span(Class("name"), g.Text(fileEntry.Entry.Name())),
		),
		actionNode,
	)
}

// FileItem renders a single file item
func FileItem(fileEntry models.FileEntry) g.Node {
	entry := fileEntry.Entry
	path := fileEntry.Path

	info, err := entry.Info()
	var sizeStr string
	var modTimeStr string

	if err == nil {
		sizeStr = FormatSize(info.Size())
		modTimeStr = info.ModTime().Format("2006-01-02 15:04:05")
	} else {
		sizeStr = "?"
		modTimeStr = "?"
	}

	isImage := IsImageFile(entry.Name())
	var iconNode g.Node

	if isImage {
		// Use image thumbnail for images
		iconNode = Img(
			Class("thumbnail"),
			Src("/preview/"+path+"?s=300&v="+config.PreviewVersion),
			Alt(entry.Name()),
			g.Attr("loading", "lazy"),
		)
	} else {
		// Use emoji icon for non-images
		icon := FileIcon(entry.Name())
		iconNode = Span(Class("icon"), g.Text(icon))
	}

	// Render metadata if available
	var metadataNode g.Node
	if fileEntry.Metadata != nil {
		metadataNode = FileMetadata(fileEntry.Metadata)
	}

	nodes := []g.Node{
		iconNode,
		Span(Class("name"), g.Text(entry.Name())),
		Span(Class("size"), g.Text(sizeStr)),
		Span(Class("modified"), g.Text(modTimeStr)),
	}

	if metadataNode != nil {
		nodes = append(nodes, metadataNode)
	}

	nodes = append(nodes, A(
		Href("/download/"+path),
		Class("download-btn"),
		g.Text("⬇️ Download"),
	))

	if fileEntry.Task != nil {
		nodes = append(nodes, TaskStatusBadge(fileEntry.Task.Status))
	} else {
		nodes = append(nodes, ActionSelect(path, entry.Name(), false))
	}

	return Div(
		Class("file-item file"),
		g.Group(nodes),
	)
}

// ActionSelect renders a dropdown to select actions for a file or folder
func ActionSelect(path, name string, isDir bool) g.Node {
	return Div(
		Class("action-select"),
		Form(
			g.Attr("style", "display: inline;"),
			Input(Type("hidden"), Name("path"), Value(path)),
			Input(Type("hidden"), Name("name"), Value(name)),
			Input(Type("hidden"), Name("is_dir"), Value(fmt.Sprintf("%t", isDir))),
			Select(
				Class("action-dropdown"),
				Name("action_code"),
				g.Attr("hx-post", "/api/tasks/enqueue"),
				g.Attr("hx-trigger", "change"),
				g.Attr("hx-swap", "outerHTML"),
				g.Attr("hx-target", "closest .action-select"),
				Option(
					Value(""),
					g.Attr("selected", ""),
					g.Text("Choose action..."),
				),
				Option(Value("copy"), g.Text("📋 Copy")),
				Option(Value("move"), g.Text("➡️ Move")),
				Option(Value("delete"), g.Text("🗑️ Delete")),
				Option(Value("archive"), g.Text("📦 Archive")),
				Option(Value("rename"), g.Text("✏️ Rename")),
			),
		),
	)
}

// IsImageFile checks if a file is an image based on its extension
func IsImageFile(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp", ".psd", ".svg", ".pdf", ".ai", ".crw", ".heic", ".tif", ".tiff", ".mp4", ".mov":
		return true
	default:
		return false
	}
}

// FileMetadata creates a node to display file metadata (EXIF, video info, etc.)
func FileMetadata(metadata *models.FileMetadata) g.Node {
	var items []string

	// Camera info
	if metadata.CameraModel != "" {
		camera := metadata.CameraModel
		if metadata.CameraMake != "" && !strings.Contains(metadata.CameraModel, metadata.CameraMake) {
			camera = metadata.CameraMake + " " + camera
		}
		items = append(items, "📷 "+camera)
	}

	// Dimensions/Resolution
	if metadata.Width > 0 && metadata.Height > 0 {
		items = append(items, fmt.Sprintf("📐 %dx%d", metadata.Width, metadata.Height))
	}

	// Date taken (normalized field for both images and videos)
	if metadata.DateTaken != nil {
		items = append(items, "📅 "+metadata.DateTaken.Format("2006-01-02 15:04"))
	}

	// Duration (for videos)
	if metadata.Duration != nil {
		items = append(items, "⏱️ "+metadata.Duration.String())
	}

	// Camera/video settings
	var settings []string
	if metadata.FocalLength != "" {
		settings = append(settings, metadata.FocalLength)
	}
	if metadata.FNumber != "" {
		settings = append(settings, metadata.FNumber)
	}
	if metadata.ExposureTime != "" {
		settings = append(settings, metadata.ExposureTime)
	}
	if metadata.ISO != "" {
		settings = append(settings, "ISO "+metadata.ISO)
	}
	if len(settings) > 0 {
		items = append(items, "⚙️ "+strings.Join(settings, ", "))
	}

	// GPS coordinates
	if metadata.Latitude != nil && metadata.Longitude != nil {
		items = append(items, fmt.Sprintf("📍 %.6f, %.6f", *metadata.Latitude, *metadata.Longitude))
	}

	// Lens info
	if metadata.Lens != "" {
		items = append(items, "🔍 "+metadata.Lens)
	}

	if len(items) == 0 {
		return nil
	}

	// Create a metadata section
	return Span(
		Class("metadata"),
		g.Text(strings.Join(items, " • ")),
	)
}

// FileIcon returns an emoji icon based on file extension
func FileIcon(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".txt", ".md", ".log":
		return "📄"
	case ".pdf":
		return "📕"
	case ".jpg", ".jpeg", ".png", ".gif", ".bmp", ".svg", ".webp", ".ai", ".crw":
		return "🖼️"
	case ".mp4", ".avi", ".mkv", ".mov":
		return "🎬"
	case ".mp3", ".wav", ".flac", ".ogg":
		return "🎵"
	case ".zip", ".tar", ".gz", ".rar", ".7z":
		return "📦"
	case ".go":
		return "🐹"
	case ".py":
		return "🐍"
	case ".js", ".ts":
		return "💛"
	case ".html", ".css":
		return "🌐"
	case ".json", ".xml", ".yaml", ".yml":
		return "⚙️"
	default:
		return "📄"
	}
}

// FormatSize formats a file size in bytes to a human-readable string
func FormatSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(size)/float64(div), "KMGTPE"[exp])
}
