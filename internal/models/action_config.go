package models

import (
	"bytes"
	"path/filepath"
	"sort"
	"text/template"
	"time"
)

// TemplateData is the data structure passed to rename templates
type TemplateData struct {
	// File information
	OriginalPath string // Original file path
	OriginalName string // Original filename
	BaseName     string // Filename without extension
	Extension    string // File extension (including dot)
	ParentDir    string // Parent directory name

	// Metadata from FileMetadata
	Metadata *FileMetadata

	// Helper fields for templates
	Year  int // Year from DateTaken (or 0 if not available)
	Month int // Month from DateTaken (or 0 if not available)
	Day   int // Day from DateTaken (or 0 if not available)
}

// NewTemplateData creates a TemplateData from a file path and metadata
func NewTemplateData(path string, metadata *FileMetadata) *TemplateData {
	ext := filepath.Ext(path)
	baseName := filepath.Base(path)
	if ext != "" {
		baseName = baseName[:len(baseName)-len(ext)]
	}

	td := &TemplateData{
		OriginalPath: path,
		OriginalName: filepath.Base(path),
		BaseName:     baseName,
		Extension:    ext,
		ParentDir:    filepath.Base(filepath.Dir(path)),
		Metadata:     metadata,
	}

	// Extract date components if available
	if metadata != nil && metadata.DateTaken != nil {
		td.Year = metadata.DateTaken.Year()
		td.Month = int(metadata.DateTaken.Month())
		td.Day = metadata.DateTaken.Day()
	}

	return td
}

// ExecuteTemplate executes a template string and returns the new path
func ExecuteTemplate(templateStr string, path string, metadata *FileMetadata) (string, error) {
	// Create template with helper functions
	tmpl, err := template.New("action").Funcs(template.FuncMap{
		"formatDate": func(t *time.Time, layout string) string {
			if t == nil {
				return ""
			}
			return t.Format(layout)
		},
		"hasMetadata": func(m *FileMetadata) bool {
			return m != nil
		},
		"hasDateTaken": func(m *FileMetadata) bool {
			return m != nil && m.DateTaken != nil
		},
		"trimPrefix": func(s, prefix string) string {
			if len(s) >= len(prefix) && s[:len(prefix)] == prefix {
				return s[len(prefix):]
			}
			return s
		},
		"trimSuffix": func(s, suffix string) string {
			if len(s) >= len(suffix) && s[len(s)-len(suffix):] == suffix {
				return s[:len(s)-len(suffix)]
			}
			return s
		},
	}).Parse(templateStr)

	if err != nil {
		return "", err
	}

	// Execute template
	data := NewTemplateData(path, metadata)
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// MatchesFilters checks if a file path matches the action's filters
// Returns true if the file should be included based on the filter rules
func MatchesFilters(filters []ActionFilter, path string, isDir bool) bool {
	// Sort filters by order
	sort.Slice(filters, func(i, j int) bool {
		return filters[i].Order < filters[j].Order
	})

	// Default behavior: if no filters, include everything
	if len(filters) == 0 {
		return true
	}

	fileName := filepath.Base(path)
	included := false

	// Process filters in order
	for _, filter := range filters {
		matched, err := filepath.Match(filter.Glob, fileName)
		if err != nil {
			continue
		}

		if matched {
			switch filter.Kind {
			case "include":
				included = true
			case "exclude":
				included = false
			}
		}
	}

	return included
}
