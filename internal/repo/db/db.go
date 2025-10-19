package db

import (
	"errors"
	"fmt"
	"path/filepath"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"quinn.io/file-browser/internal/models"
)

// DB wraps the GORM database connection
type DB struct {
	*gorm.DB
}

// New creates and initializes a new database connection
func New(dataDir string) (*DB, error) {
	dbPath := filepath.Join(dataDir, "file-browser.db")

	gormDB, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Auto-migrate the schema
	if err := gormDB.AutoMigrate(&models.QueuedAction{}); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return &DB{DB: gormDB}, nil
}

// EnqueueAction adds a new action to the queue
func (db *DB) EnqueueAction(path, name string, isDir bool, action string) (*models.QueuedAction, error) {
	// If this is a directory action, check that no child items have pending actions
	if isDir {
		hasChildActions, err := db.hasActionsInDirectory(path)
		if err != nil {
			return nil, fmt.Errorf("failed to check for child actions: %w", err)
		}
		if hasChildActions {
			return nil, fmt.Errorf("cannot apply action to directory: items within this directory have enqueued actions")
		}
	}

	queuedAction := &models.QueuedAction{
		Path:   path,
		Name:   name,
		IsDir:  isDir,
		Action: action,
		Status: models.ActionStatusPending,
	}

	if err := db.Create(queuedAction).Error; err != nil {
		return nil, fmt.Errorf("failed to enqueue action: %w", err)
	}

	return queuedAction, nil
}

// GetPendingActions retrieves all pending actions
func (db *DB) GetPendingActions() ([]models.QueuedAction, error) {
	var actions []models.QueuedAction
	err := db.Where("status = ?", models.ActionStatusPending).
		Order("created_at ASC").
		Find(&actions).Error

	if err != nil {
		return nil, fmt.Errorf("failed to get pending actions: %w", err)
	}

	return actions, nil
}

// UpdateActionStatus updates the status of a queued action
func (db *DB) UpdateActionStatus(id uint, status models.ActionStatus, errorMsg string) error {
	updates := map[string]any{
		"status": status,
	}

	if errorMsg != "" {
		updates["error"] = errorMsg
	}

	if err := db.Model(&models.QueuedAction{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update action status: %w", err)
	}

	return nil
}

// GetAllActions retrieves all actions with optional status filter
func (db *DB) GetAllActions(status models.ActionStatus) ([]models.QueuedAction, error) {
	var actions []models.QueuedAction
	query := db.Order("created_at DESC")

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Find(&actions).Error; err != nil {
		return nil, fmt.Errorf("failed to get actions: %w", err)
	}

	return actions, nil
}

// GetActionForPath retrieves the most recent non-completed action for a path or its parent folder
// Returns nil if no action is found (not an error - this is expected for most files)
func (db *DB) GetActionForPath(path string) (*models.QueuedAction, error) {
	var action models.QueuedAction

	// Check for actions on this exact path first, then parent paths
	// Exclude completed actions
	err := db.Where("path = ? AND status != ?", path, models.ActionStatusCompleted).
		Order("created_at DESC").
		First(&action).Error

	if err == nil {
		return &action, nil
	}

	// If not found, check parent folders
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// Check if any parent folder has an action (folder actions apply to descendants)
		err = db.Where("is_dir = ? AND status != ? AND ? LIKE path || '%'", true, models.ActionStatusCompleted, path).
			Order("created_at DESC").
			First(&action).Error

		if err == nil {
			return &action, nil
		}

		// No action found - this is expected, not an error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
	}

	// Actual error occurred
	return nil, fmt.Errorf("failed to query action for path %s: %w", path, err)
}

// GetActionsPaginated retrieves actions with pagination
func (db *DB) GetActionsPaginated(page, perPage int, status models.ActionStatus) (*models.ActionPage, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}

	var actions []models.QueuedAction
	var totalCount int64

	query := db.Model(&models.QueuedAction{})
	if status != "" {
		query = query.Where("status = ?", status)
	}

	// Get total count
	if err := query.Count(&totalCount).Error; err != nil {
		return nil, fmt.Errorf("failed to count actions: %w", err)
	}

	// Calculate pagination
	totalPages := int((totalCount + int64(perPage) - 1) / int64(perPage))
	offset := (page - 1) * perPage

	// Get paginated results
	if err := query.Order("created_at DESC").Limit(perPage).Offset(offset).Find(&actions).Error; err != nil {
		return nil, fmt.Errorf("failed to get actions: %w", err)
	}

	return &models.ActionPage{
		Actions: actions,
		PaginationInfo: models.PaginationInfo{
			CurrentPage:  page,
			TotalPages:   totalPages,
			TotalCount:   totalCount,
			ItemsPerPage: perPage,
			ItemsShown:   len(actions),
		},
	}, nil
}

// hasActionsInDirectory checks if there are any non-completed actions on items within a directory
func (db *DB) hasActionsInDirectory(dirPath string) (bool, error) {
	var count int64

	// Check for any non-completed actions where the path starts with dirPath/
	// This finds all items within the directory (but not the directory itself)
	err := db.Model(&models.QueuedAction{}).
		Where("status != ? AND path LIKE ? AND path != ?",
			models.ActionStatusCompleted,
			dirPath+"/%",
			dirPath).
		Count(&count).Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}
