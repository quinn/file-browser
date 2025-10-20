package models

import (
	"time"

	"gorm.io/gorm"
)

// TaskStatus represents the status of a queued task
type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusProcessing TaskStatus = "processing"
	TaskStatusCompleted  TaskStatus = "completed"
	TaskStatusFailed     TaskStatus = "failed"
)

// Task represents a task queued for processing on a file or folder
type Task struct {
	ID         uint           `gorm:"primarykey" json:"id"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
	
	// File or folder details
	Path       string `gorm:"not null;index" json:"path"`        // Full path to the file/folder
	Name       string `gorm:"not null" json:"name"`              // File/folder name
	IsDir      bool   `gorm:"not null" json:"is_dir"`            // Whether it's a directory
	
	// Task details
	ActionCode string     `gorm:"not null;index" json:"action_code"`  // Action code (foreign key to actions.code)
	Action     Action     `gorm:"foreignKey:ActionCode;references:Code" json:"-"` // Associated action
	Status     TaskStatus `gorm:"not null;index;default:pending" json:"status"`
	
	// Additional metadata
	Metadata   string `json:"metadata,omitempty"`                // JSON string for any additional data
	Error      string `json:"error,omitempty"`                   // Error message if failed
}

// TaskPage represents a page of tasks with pagination info
type TaskPage struct {
	Tasks          []Task
	PaginationInfo PaginationInfo
}
