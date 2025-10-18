package server

import (
	"bytes"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"quinn.io/file-browser/internal/models"
	"quinn.io/file-browser/internal/views/pages"
)

// EnqueueActionRequest represents the request to enqueue an action
type EnqueueActionRequest struct {
	Path   string `json:"path" binding:"required"`
	Name   string `json:"name" binding:"required"`
	IsDir  bool   `json:"is_dir"`
	Action string `json:"action" binding:"required"`
}

// enqueueActionHandler handles requests to enqueue an action
func (s *Server) enqueueActionHandler(c echo.Context) error {
	var req EnqueueActionRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	if req.Action == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Action is required",
		})
	}

	action, err := s.db.EnqueueAction(req.Path, req.Name, req.IsDir, req.Action)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to enqueue action",
		})
	}

	return c.JSON(http.StatusCreated, action)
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
