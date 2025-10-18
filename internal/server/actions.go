package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"quinn.io/file-browser/internal/models"
	"quinn.io/file-browser/internal/views/components"
	"quinn.io/file-browser/internal/views/pages"
)

// ToastData represents a toast notification
type ToastData struct {
	Message string `json:"message"`
	Type    string `json:"type"`
}

// triggerToast sends an HTMX trigger header to show a toast notification
func triggerToast(c echo.Context, message, toastType string) {
	eventData := map[string]interface{}{
		"showToast": ToastData{
			Message: message,
			Type:    toastType,
		},
	}
	if jsonData, err := json.Marshal(eventData); err == nil {
		c.Response().Header().Set("HX-Trigger", string(jsonData))
	}
}

// enqueueActionHandler handles requests to enqueue an action
func (s *Server) enqueueActionHandler(c echo.Context) error {
	// Parse form data
	path := c.FormValue("path")
	name := c.FormValue("name")
	action := c.FormValue("action")
	isDirStr := c.FormValue("is_dir")

	// Validate required fields
	if path == "" || name == "" || action == "" {
		triggerToast(c, "Missing required fields", "error")
		return fmt.Errorf("missing required fields")
	}

	// Parse is_dir as boolean
	isDir := isDirStr == "true"

	// Enqueue the action
	queuedAction, err := s.db.EnqueueAction(path, name, isDir, action)
	if err != nil {
		triggerToast(c, "Failed to enqueue action", "error")
		return fmt.Errorf("failed to enqueue action: %w", err)
	}

	// Trigger success toast
	triggerToast(c, fmt.Sprintf(`Action "%s" queued for %s`, action, name), "success")

	// Return HTML for the status badge to replace the dropdown
	statusBadge := components.ActionStatusBadge(queuedAction)
	var buf bytes.Buffer
	if err := statusBadge.Render(&buf); err != nil {
		return fmt.Errorf("failed to render status badge: %w", err)
	}
	return c.HTML(http.StatusOK, buf.String())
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
		return c.String(http.StatusInternalServerError, "Error retrieving actions")
	}

	// Render page
	pageNode := pages.Actions(actionPage, statusFilter)
	var buf bytes.Buffer
	_ = pageNode.Render(&buf)
	return c.HTML(http.StatusOK, buf.String())
}
