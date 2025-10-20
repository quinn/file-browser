package models

import (
	"time"

	"gorm.io/gorm"
)

// Action represents a type of action that can be performed on files/folders
type Action struct {
	Code      string         `gorm:"primaryKey" json:"code"` // Primary key: e.g., "copy", "move", "delete"
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Action details
	Name        string `gorm:"not null" json:"name"`        // Display name: "Copy", "Move", "Delete"
	Description string `json:"description"`                 // Description of what this action does
	Icon        string `json:"icon,omitempty"`              // Optional icon/emoji
	Enabled     bool   `gorm:"default:true" json:"enabled"` // Whether this action is currently enabled
	Order       int    `gorm:"default:0" json:"order"`      // Display order in UI
}

// DefaultActions returns the standard set of actions
func DefaultActions() []Action {
	return []Action{
		{Code: "delete", Name: "Delete", Description: "Delete file or folder", Icon: "🗑️", Enabled: true, Order: 3},
	}
}
