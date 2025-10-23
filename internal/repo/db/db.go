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
	if err := gormDB.AutoMigrate(&models.Action{}, &models.ActionFilter{}, &models.ActionCommand{}, &models.Task{}); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	// // Initialize default actions if none exist
	// var count int64
	// if err := gormDB.Model(&models.Action{}).Count(&count).Error; err != nil {
	// 	return nil, fmt.Errorf("failed to count actions: %w", err)
	// }
	// if count == 0 {
	// 	defaultActions := models.DefaultActions()
	// 	for _, action := range defaultActions {
	// 		if err := gormDB.Create(&action).Error; err != nil {
	// 			return nil, fmt.Errorf("failed to create default action: %w", err)
	// 		}
	// 	}
	// }

	return &DB{DB: gormDB}, nil
}

// EnqueueTask adds a new task to the queue
func (db *DB) EnqueueTask(path, name string, isDir bool, actionCode string) (*models.Task, error) {
	// If this is a directory task, check that no child items have pending tasks
	if isDir {
		hasChildTasks, err := db.hasTasksInDirectory(path)
		if err != nil {
			return nil, fmt.Errorf("failed to check for child tasks: %w", err)
		}
		if hasChildTasks {
			return nil, fmt.Errorf("cannot apply task to directory: items within this directory have enqueued tasks")
		}
	}

	task := &models.Task{
		Path:       path,
		Name:       name,
		IsDir:      isDir,
		ActionCode: actionCode,
		Status:     models.TaskStatusPending,
	}

	if err := db.Create(task).Error; err != nil {
		return nil, fmt.Errorf("failed to enqueue task: %w", err)
	}

	return task, nil
}

// GetPendingTasks retrieves all pending tasks
func (db *DB) GetPendingTasks() ([]models.Task, error) {
	var tasks []models.Task
	err := db.Where("status = ?", models.TaskStatusPending).
		Order("created_at ASC").
		Find(&tasks).Error

	if err != nil {
		return nil, fmt.Errorf("failed to get pending tasks: %w", err)
	}

	return tasks, nil
}

// UpdateTaskStatus updates the status of a queued task
func (db *DB) UpdateTaskStatus(id uint, status models.TaskStatus, errorMsg string) error {
	updates := map[string]any{
		"status": status,
	}

	if errorMsg != "" {
		updates["error"] = errorMsg
	}

	if err := db.Model(&models.Task{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update task status: %w", err)
	}

	return nil
}

// GetAllTasks retrieves all tasks with optional status filter
func (db *DB) GetAllTasks(status models.TaskStatus) ([]models.Task, error) {
	var tasks []models.Task
	query := db.Order("created_at DESC")

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Find(&tasks).Error; err != nil {
		return nil, fmt.Errorf("failed to get tasks: %w", err)
	}

	return tasks, nil
}

// GetTaskForPath retrieves the most recent non-completed task for a path or its parent folder
// Returns nil if no task is found (not an error - this is expected for most files)
func (db *DB) GetTaskForPath(path string) (*models.Task, error) {
	var task models.Task

	// Check for tasks on this exact path first, then parent paths
	// Exclude completed tasks
	err := db.Where("path = ? AND status != ?", path, models.TaskStatusCompleted).
		Order("created_at DESC").
		First(&task).Error

	if err == nil {
		return &task, nil
	}

	// If not found, check parent folders
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// Check if any parent folder has a task (folder tasks apply to descendants)
		err = db.Where("is_dir = ? AND status != ? AND ? LIKE path || '%'", true, models.TaskStatusCompleted, path).
			Order("created_at DESC").
			First(&task).Error

		if err == nil {
			return &task, nil
		}

		// No task found - this is expected, not an error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
	}

	// Actual error occurred
	return nil, fmt.Errorf("failed to query task for path %s: %w", path, err)
}

// GetTasksPaginated retrieves tasks with pagination
func (db *DB) GetTasksPaginated(page, perPage int, status models.TaskStatus) (*models.TaskPage, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}

	var tasks []models.Task
	var totalCount int64

	query := db.Model(&models.Task{})
	if status != "" {
		query = query.Where("status = ?", status)
	}

	// Get total count
	if err := query.Count(&totalCount).Error; err != nil {
		return nil, fmt.Errorf("failed to count tasks: %w", err)
	}

	// Calculate pagination
	totalPages := int((totalCount + int64(perPage) - 1) / int64(perPage))
	offset := (page - 1) * perPage

	// Get paginated results
	if err := query.Order("created_at DESC").Limit(perPage).Offset(offset).Find(&tasks).Error; err != nil {
		return nil, fmt.Errorf("failed to get tasks: %w", err)
	}

	return &models.TaskPage{
		Tasks: tasks,
		PaginationInfo: models.PaginationInfo{
			CurrentPage:  page,
			TotalPages:   totalPages,
			TotalCount:   totalCount,
			ItemsPerPage: perPage,
			ItemsShown:   len(tasks),
		},
	}, nil
}

// hasTasksInDirectory checks if there are any non-completed tasks on items within a directory
func (db *DB) hasTasksInDirectory(dirPath string) (bool, error) {
	var count int64

	// Check for any non-completed tasks where the path starts with dirPath/
	// This finds all items within the directory (but not the directory itself)
	err := db.Model(&models.Task{}).
		Where("status != ? AND path LIKE ? AND path != ?",
			models.TaskStatusCompleted,
			dirPath+"/%",
			dirPath).
		Count(&count).Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// ========== Action CRUD Methods ==========

// GetAllActions retrieves all actions
func (db *DB) GetAllActions() ([]models.Action, error) {
	var actions []models.Action
	if err := db.Order("`order` ASC, name ASC").Find(&actions).Error; err != nil {
		return nil, fmt.Errorf("failed to get actions: %w", err)
	}
	return actions, nil
}

// GetEnabledActions retrieves only enabled actions
func (db *DB) GetEnabledActions() ([]models.Action, error) {
	var actions []models.Action
	if err := db.Where("enabled = ?", true).Order("`order` ASC, name ASC").Find(&actions).Error; err != nil {
		return nil, fmt.Errorf("failed to get enabled actions: %w", err)
	}
	return actions, nil
}

// GetActionByCode retrieves an action by its code (primary key)
func (db *DB) GetActionByCode(code string) (*models.Action, error) {
	var action models.Action
	if err := db.First(&action, "code = ?", code).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("action not found")
		}
		return nil, fmt.Errorf("failed to get action: %w", err)
	}
	return &action, nil
}

// CreateAction creates a new action
func (db *DB) CreateAction(action *models.Action) error {
	if err := db.Create(action).Error; err != nil {
		return fmt.Errorf("failed to create action: %w", err)
	}
	return nil
}

// UpdateAction updates an existing action
func (db *DB) UpdateAction(action *models.Action) error {
	if err := db.Save(action).Error; err != nil {
		return fmt.Errorf("failed to update action: %w", err)
	}
	return nil
}

// DeleteAction deletes an action by code (soft delete)
func (db *DB) DeleteAction(code string) error {
	if err := db.Where("code = ?", code).Delete(&models.Action{}).Error; err != nil {
		return fmt.Errorf("failed to delete action: %w", err)
	}
	return nil
}

// ========== ActionFilter Methods ==========

// GetActionFilters retrieves all filters for an action
func (db *DB) GetActionFilters(actionCode string) ([]models.ActionFilter, error) {
	var filters []models.ActionFilter
	if err := db.Where("action_code = ?", actionCode).Order("`order` ASC").Find(&filters).Error; err != nil {
		return nil, fmt.Errorf("failed to get action filters: %w", err)
	}
	return filters, nil
}

// CreateActionFilter creates a new filter for an action
func (db *DB) CreateActionFilter(filter *models.ActionFilter) error {
	if err := db.Create(filter).Error; err != nil {
		return fmt.Errorf("failed to create action filter: %w", err)
	}
	return nil
}

// DeleteActionFilter deletes a filter
func (db *DB) DeleteActionFilter(actionCode, glob string) error {
	if err := db.Where("action_code = ? AND glob = ?", actionCode, glob).Delete(&models.ActionFilter{}).Error; err != nil {
		return fmt.Errorf("failed to delete action filter: %w", err)
	}
	return nil
}

// DeleteAllActionFilters deletes all filters for an action
func (db *DB) DeleteAllActionFilters(actionCode string) error {
	if err := db.Where("action_code = ?", actionCode).Delete(&models.ActionFilter{}).Error; err != nil {
		return fmt.Errorf("failed to delete action filters: %w", err)
	}
	return nil
}

// ========== ActionCommand Methods ==========

// GetActionCommand retrieves the command for an action
func (db *DB) GetActionCommand(actionCode string) (*models.ActionCommand, error) {
	var command models.ActionCommand
	if err := db.First(&command, "action_code = ?", actionCode).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // No command configured
		}
		return nil, fmt.Errorf("failed to get action command: %w", err)
	}
	return &command, nil
}

// CreateActionCommand creates or updates a command for an action
func (db *DB) CreateActionCommand(command *models.ActionCommand) error {
	if err := db.Save(command).Error; err != nil {
		return fmt.Errorf("failed to create/update action command: %w", err)
	}
	return nil
}

// DeleteActionCommand deletes the command for an action
func (db *DB) DeleteActionCommand(actionCode string) error {
	if err := db.Where("action_code = ?", actionCode).Delete(&models.ActionCommand{}).Error; err != nil {
		return fmt.Errorf("failed to delete action command: %w", err)
	}
	return nil
}

// GetActionWithConfig retrieves an action with all its filters and command
func (db *DB) GetActionWithConfig(code string) (*models.Action, []models.ActionFilter, *models.ActionCommand, error) {
	action, err := db.GetActionByCode(code)
	if err != nil {
		return nil, nil, nil, err
	}

	filters, err := db.GetActionFilters(code)
	if err != nil {
		return nil, nil, nil, err
	}

	command, err := db.GetActionCommand(code)
	if err != nil {
		return nil, nil, nil, err
	}

	return action, filters, command, nil
}
