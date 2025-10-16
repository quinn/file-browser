package components

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	g "github.com/maragudk/gomponents"
	. "github.com/maragudk/gomponents/html"
	"quinn.io/file-browser/internal/config"
)

// FileList renders a list of files and directories
func FileList(currentPath string, entries []os.DirEntry) g.Node {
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
				Href("/browse"+parentPath),
				Span(Class("icon"), g.Text("📁")),
				Span(Class("name"), g.Text("..")),
			),
		))
	}

	// Directories first, then files
	var dirs, files []os.DirEntry
	for _, entry := range entries {
		if entry.IsDir() {
			dirs = append(dirs, entry)
		} else {
			files = append(files, entry)
		}
	}

	// Render directories
	for _, entry := range dirs {
		itemPath := filepath.Join(currentPath, entry.Name())
		items = append(items, DirectoryItem(itemPath, entry))
	}

	// Render files
	for _, entry := range files {
		itemPath := filepath.Join(currentPath, entry.Name())
		items = append(items, FileItem(itemPath, entry))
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
func DirectoryItem(path string, entry os.DirEntry) g.Node {
	return Div(
		Class("file-item directory"),
		A(
			Href("/browse"+path),
			Span(Class("icon"), g.Text("📁")),
			Span(Class("name"), g.Text(entry.Name())),
		),
	)
}

// FileItem renders a single file item
func FileItem(path string, entry os.DirEntry) g.Node {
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
			Src("/preview?path="+path+"&v="+config.PreviewVersion),
			Alt(entry.Name()),
			g.Attr("loading", "lazy"),
		)
	} else {
		// Use emoji icon for non-images
		icon := GetFileIcon(entry.Name())
		iconNode = Span(Class("icon"), g.Text(icon))
	}

	return Div(
		Class("file-item file"),
		iconNode,
		Span(Class("name"), g.Text(entry.Name())),
		Span(Class("size"), g.Text(sizeStr)),
		Span(Class("modified"), g.Text(modTimeStr)),
		A(
			Href("/download"+path),
			Class("download-btn"),
			g.Text("⬇️ Download"),
		),
	)
}

// IsImageFile checks if a file is an image based on its extension
func IsImageFile(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp", ".psd", ".svg", ".pdf", ".ai":
		return true
	default:
		return false
	}
}

// GetFileIcon returns an emoji icon based on file extension
func GetFileIcon(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".txt", ".md", ".log":
		return "📄"
	case ".pdf":
		return "📕"
	case ".jpg", ".jpeg", ".png", ".gif", ".bmp", ".svg", ".webp", ".ai":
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
