package server

import (
	"fmt"
	"strconv"

	"github.com/labstack/echo/v4"
	"quinn.io/file-browser/internal/models"
	"quinn.io/file-browser/internal/views/components"
	"quinn.io/file-browser/internal/views/pages"
)

// enqueueActionHandler handles requests to enqueue an action
func (s *Server) enqueueActionHandler(c echo.Context) error {
	// Parse form data
	path := c.FormValue("path")
	name := c.FormValue("name")
	action := c.FormValue("action")
	isDirStr := c.FormValue("is_dir")

	// Validate required fields
	if path == "" || name == "" || action == "" {
		return fmt.Errorf("missing required fields")
	}

	// Parse is_dir as boolean
	isDir := isDirStr == "true"

	// Enqueue the action
	queuedAction, err := s.db.EnqueueAction(path, name, isDir, action)
	if err != nil {
		return fmt.Errorf("failed to enqueue action: %w", err)
	}

	// Trigger success toast
	triggerToast(c, fmt.Sprintf(`Action "%s" queued for %s`, action, name), "success")

	// Return HTML for the status badge to replace the dropdown
	return components.ActionStatusBadge(queuedAction.Status).Render(c.Response().Writer)
}

// actionsPageHandler renders the actions page with pagination
func (s *Server) actionsPageHandler(c echo.Context) error {
	// Parse page number
	page := 1
	if pageParam := c.QueryParam("page"); pageParam != "" {
		if p, err := strconv.Atoi(pageParam); err == nil && p > 0 {
			page = p
		}
	}

	// Parse status filter
	var statusFilter models.ActionStatus
	if statusParam := c.QueryParam("status"); statusParam != "" {
		status := models.ActionStatus(statusParam)
		statusFilter = status
	}

	// Get paginated actions
	actionPage, err := s.db.GetActionsPaginated(page, 20, statusFilter)
	if err != nil {
		return fmt.Errorf("failed to get actions: %w", err)
	}

	// Render page
	return pages.Actions(actionPage, statusFilter).Render(c.Response().Writer)
}
