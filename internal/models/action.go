package models

import (
	"time"

	"gorm.io/gorm"
)

type Model struct {
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// Action represents a type of action that can be performed on files/folders
type Action struct {
	Model
	Code string `gorm:"primaryKey" json:"code"` // Primary key: e.g., "copy", "move", "delete"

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

// ActionFilter represents a filter for an action
type ActionFilter struct {
	Model
	ActionCode string `gorm:"primaryKey" json:"action_code"`
	Glob       string `gorm:"primaryKey" json:"glob"`
	Kind       string `gorm:"check:(kind in ('include', 'exclude'))" json:"kind"` // "include" or "exclude"
	Order      int    `json:"order"`

	Action Action `gorm:"foreignKey:ActionCode;references:Code" json:"-"`
}

// ActionCommand represents a command for an action
type ActionCommand struct {
	Model
	ActionCode string `gorm:"primaryKey" json:"action_code"`
	Kind       string `gorm:"check:(kind in ('move', 'copy', 'delete'))" json:"kind"` // "move", "copy", or "delete"
	Template   string `json:"template"`                                               // Go text template for move/copy operations

	Action Action `gorm:"foreignKey:ActionCode;references:Code" json:"-"`
}

// ExecuteCommand executes an action command on a file
func (cmd *ActionCommand) ExecuteCommand(path string, metadata *FileMetadata) (string, error) {
	switch cmd.Kind {
	case "delete":
		// For delete, return empty string to indicate deletion
		return "", nil
	case "move", "copy":
		// Execute the template to get the destination path
		return ExecuteTemplate(cmd.Template, path, metadata)
	default:
		return "", nil
	}
}
