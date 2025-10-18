package models

import (
	"time"

	"gorm.io/gorm"
)

// ActionStatus represents the status of a queued action
type ActionStatus string

const (
	ActionStatusPending    ActionStatus = "pending"
	ActionStatusProcessing ActionStatus = "processing"
	ActionStatusCompleted  ActionStatus = "completed"
	ActionStatusFailed     ActionStatus = "failed"
)

// QueuedAction represents an action queued for processing on a file or folder
type QueuedAction struct {
	ID         uint           `gorm:"primarykey" json:"id"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
	
	// File or folder details
	Path       string `gorm:"not null;index" json:"path"`        // Full path to the file/folder
	Name       string `gorm:"not null" json:"name"`              // File/folder name
	IsDir      bool   `gorm:"not null" json:"is_dir"`            // Whether it's a directory
	
	// Action details
	Action     string       `gorm:"not null;index" json:"action"`  // Action type (e.g., "copy", "move", "delete")
	Status     ActionStatus `gorm:"not null;index;default:pending" json:"status"`
	
	// Additional metadata
	Metadata   string `json:"metadata,omitempty"`                // JSON string for any additional data
	Error      string `json:"error,omitempty"`                   // Error message if failed
}

// ActionPage represents a page of actions with pagination info
type ActionPage struct {
	Actions        []QueuedAction
	PaginationInfo PaginationInfo
}
