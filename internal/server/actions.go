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
	return components.ActionRow(action, fmt.Sprintf("/actions/configure/%s", action.Code)).Render(c.Response().Writer)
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
	return components.ActionRow(action, fmt.Sprintf("/actions/configure/%s", action.Code)).Render(c.Response().Writer)
}

// deleteActionHandler handles deleting an action
func (s *Server) deleteActionHandler(c echo.Context) error {
	code := c.Param("code")

	if err := s.db.DeleteAction(code); err != nil {
		return fmt.Errorf("failed to delete action: %w", err)
	}

	triggerToast(c, "Action deleted successfully", "success")
	// Return empty response - the delete swap will remove the row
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

	return components.ActionRow(action, fmt.Sprintf("/actions/configure/%s", action.Code)).Render(c.Response().Writer)
}

// ========== Action Configuration Handlers ==========

// actionConfigurationPageHandler renders the action configuration page
func (s *Server) actionConfigurationPageHandler(c echo.Context) error {
	code := c.Param("code")
	
	action, filters, command, err := s.db.GetActionWithConfig(code)
	if err != nil {
		return fmt.Errorf("failed to get action configuration: %w", err)
	}
	
	return pages.ActionConfiguration(action, filters, command).Render(c.Response().Writer)
}

// createFilterHandler handles creating a new filter for an action
func (s *Server) createFilterHandler(c echo.Context) error {
	code := c.Param("code")
	
	// Check if this is the first filter
	existingFilters, err := s.db.GetActionFilters(code)
	if err != nil {
		return fmt.Errorf("failed to check existing filters: %w", err)
	}
	isFirstFilter := len(existingFilters) == 0
	
	// Parse form data
	glob := c.FormValue("glob")
	kind := c.FormValue("kind")
	orderStr := c.FormValue("order")
	
	if glob == "" || kind == "" {
		return fmt.Errorf("missing required fields")
	}
	
	order := 1
	if orderStr != "" {
		if o, err := strconv.Atoi(orderStr); err == nil {
			order = o
		}
	}
	
	filter := &models.ActionFilter{
		ActionCode: code,
		Glob:       glob,
		Kind:       kind,
		Order:      order,
	}
	
	if err := s.db.CreateActionFilter(filter); err != nil {
		return fmt.Errorf("failed to create filter: %w", err)
	}
	
	triggerToast(c, "Filter added successfully", "success")
	
	// If this is the first filter, also send OOB swap to remove empty message
	if isFirstFilter {
		c.Response().Write([]byte(`<tr id="empty-filter-row" hx-swap-oob="delete"></tr>`))
	}
	
	// Return the new filter row
	return pages.FilterRow(filter).Render(c.Response().Writer)
}

// deleteFilterHandler handles deleting a filter
func (s *Server) deleteFilterHandler(c echo.Context) error {
	code := c.Param("code")
	glob := c.Param("glob")
	
	// URL decode the glob pattern (it may contain special characters like *)
	// Note: Echo already does basic decoding, but the glob param is already decoded
	
	if err := s.db.DeleteActionFilter(code, glob); err != nil {
		return fmt.Errorf("failed to delete filter: %w", err)
	}
	
	// Check if this was the last filter
	remainingFilters, err := s.db.GetActionFilters(code)
	if err != nil {
		return fmt.Errorf("failed to check remaining filters: %w", err)
	}
	
	triggerToast(c, "Filter deleted successfully", "success")
	
	// If this was the last filter, send OOB swap to add empty message back
	if len(remainingFilters) == 0 {
		emptyRow := `<tr id="empty-filter-row" hx-swap-oob="beforeend:#filters-tbody"><td colspan="4" class="empty-message">No filters configured. All files will be included.</td></tr>`
		return c.HTML(200, emptyRow)
	}
	
	return nil
}

// saveCommandHandler handles saving/updating an action command
func (s *Server) saveCommandHandler(c echo.Context) error {
	code := c.Param("code")
	
	// Parse form data
	kind := c.FormValue("kind")
	template := c.FormValue("template")
	
	if kind == "" {
		return fmt.Errorf("missing required field: kind")
	}
	
	command := &models.ActionCommand{
		ActionCode: code,
		Kind:       kind,
		Template:   template,
	}
	
	if err := s.db.CreateActionCommand(command); err != nil {
		return fmt.Errorf("failed to save command: %w", err)
	}
	
	triggerToast(c, "Command saved successfully", "success")
	return nil
}
