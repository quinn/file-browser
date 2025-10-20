package server

import (
	"fmt"
	"strconv"

	"github.com/labstack/echo/v4"
	"quinn.io/file-browser/internal/models"
	"quinn.io/file-browser/internal/views/components"
	"quinn.io/file-browser/internal/views/pages"
)

// enqueueTaskHandler handles requests to enqueue a task
func (s *Server) enqueueTaskHandler(c echo.Context) error {
	// Parse form data
	path := c.FormValue("path")
	name := c.FormValue("name")
	actionCode := c.FormValue("action_code")
	isDirStr := c.FormValue("is_dir")

	// Validate required fields
	if path == "" || name == "" || actionCode == "" {
		return fmt.Errorf("missing required fields")
	}

	// Parse is_dir as boolean
	isDir := isDirStr == "true"

	// Enqueue the task
	task, err := s.db.EnqueueTask(path, name, isDir, actionCode)
	if err != nil {
		return fmt.Errorf("failed to enqueue task: %w", err)
	}

	// Get action details for display
	action, _ := s.db.GetActionByCode(actionCode)
	actionName := actionCode
	if action != nil {
		actionName = action.Name
	}

	// Trigger success toast
	triggerToast(c, fmt.Sprintf(`Task "%s" queued for %s`, actionName, name), "success")

	// Return HTML for the status badge to replace the dropdown
	return components.TaskStatusBadge(task.Status).Render(c.Response().Writer)
}

// tasksPageHandler renders the tasks page with pagination
func (s *Server) tasksPageHandler(c echo.Context) error {
	// Parse page number
	page := 1
	if pageParam := c.QueryParam("page"); pageParam != "" {
		if p, err := strconv.Atoi(pageParam); err == nil && p > 0 {
			page = p
		}
	}

	// Parse status filter
	var statusFilter models.TaskStatus
	if statusParam := c.QueryParam("status"); statusParam != "" {
		status := models.TaskStatus(statusParam)
		statusFilter = status
	}

	// Get paginated tasks
	taskPage, err := s.db.GetTasksPaginated(page, 20, statusFilter)
	if err != nil {
		return fmt.Errorf("failed to get tasks: %w", err)
	}

	// Render page
	return pages.Tasks(taskPage, statusFilter).Render(c.Response().Writer)
}

// ========== Action Management Handlers ==========

// actionsManagementPageHandler renders the actions management page
func (s *Server) actionsManagementPageHandler(c echo.Context) error {
	actions, err := s.db.GetAllActions()
	if err != nil {
		return fmt.Errorf("failed to get actions: %w", err)
	}

	return pages.ActionsManagement(actions).Render(c.Response().Writer)
}

// createActionHandler handles creating a new action
func (s *Server) createActionHandler(c echo.Context) error {
	action := &models.Action{
		Code:        c.FormValue("code"),
		Name:        c.FormValue("name"),
		Description: c.FormValue("description"),
		Icon:        c.FormValue("icon"),
		Enabled:     c.FormValue("enabled") == "true",
	}

	if orderStr := c.FormValue("order"); orderStr != "" {
		if order, err := strconv.Atoi(orderStr); err == nil {
			action.Order = order
		}
	}

	if err := s.db.CreateAction(action); err != nil {
		return fmt.Errorf("failed to create action: %w", err)
	}

	triggerToast(c, "Action created successfully", "success")
	c.Response().Header().Set("HX-Redirect", "/actions/manage")
	return nil
}

// updateActionHandler handles updating an existing action
func (s *Server) updateActionHandler(c echo.Context) error {
	code := c.Param("code")

	action, err := s.db.GetActionByCode(code)
	if err != nil {
		return err
	}

	// Update fields (cannot change code since it's the primary key)
	action.Name = c.FormValue("name")
	action.Description = c.FormValue("description")
	action.Icon = c.FormValue("icon")
	action.Enabled = c.FormValue("enabled") == "true"

	if orderStr := c.FormValue("order"); orderStr != "" {
		if order, err := strconv.Atoi(orderStr); err == nil {
			action.Order = order
		}
	}

	if err := s.db.UpdateAction(action); err != nil {
		return fmt.Errorf("failed to update action: %w", err)
	}

	triggerToast(c, "Action updated successfully", "success")
	c.Response().Header().Set("HX-Redirect", "/actions/manage")
	return nil
}

// deleteActionHandler handles deleting an action
func (s *Server) deleteActionHandler(c echo.Context) error {
	code := c.Param("code")

	if err := s.db.DeleteAction(code); err != nil {
		return fmt.Errorf("failed to delete action: %w", err)
	}

	triggerToast(c, "Action deleted successfully", "success")
	c.Response().Header().Set("HX-Redirect", "/actions/manage")
	return nil
}

// toggleActionHandler handles toggling action enabled state
func (s *Server) toggleActionHandler(c echo.Context) error {
	code := c.Param("code")

	action, err := s.db.GetActionByCode(code)
	if err != nil {
		return err
	}

	action.Enabled = !action.Enabled
	if err := s.db.UpdateAction(action); err != nil {
		return fmt.Errorf("failed to toggle action: %w", err)
	}

	return components.ActionRow(action).Render(c.Response().Writer)
}
