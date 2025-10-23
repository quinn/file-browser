package server

import (
	"embed"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.quinn.io/ccf/assets"
	"quinn.io/file-browser/internal/repo/db"
	"quinn.io/file-browser/internal/views/pages"
)

//go:embed public
var assetsFS embed.FS

type Server struct {
	rootPath string
	port     string
	db       *db.DB
}

func New(rootPath, port string) (*Server, error) {
	// Initialize database
	database, err := db.New("")
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	return &Server{
		rootPath: rootPath,
		port:     port,
		db:       database,
	}, nil
}

func (s *Server) Start() error {
	e := echo.New()
	e.HTTPErrorHandler = HTTPErrorHandler
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Attach fingerprinted assets
	assets.Attach(
		e,
		"assets",                 // URL prefix -> /assets
		"internal/server/public", // local directory path
		assetsFS,                 // embedded FS
		os.Getenv("USE_EMBEDDED_ASSETS") == "true", // use embedded by default in production
	)

	// File system routes with security middleware
	e.GET("/", s.browseHandler, s.pathSecurityMiddleware)
	e.GET("/browse/*", s.browseHandler, s.pathSecurityMiddleware)
	e.GET("/download/*", s.downloadHandler, s.pathSecurityMiddleware)
	e.GET("/preview/*", s.previewHandler, s.pathSecurityMiddleware)

	// Tasks page (queued work items)
	e.GET("/tasks", s.tasksPageHandler)

	// Task queue API endpoints
	e.POST("/api/tasks/enqueue", s.enqueueTaskHandler)

	// Action management (CRUD for action types)
	e.GET("/actions/manage", s.actionsManagementPageHandler)
	e.GET("/actions/configure/:code", s.actionConfigurationPageHandler)
	e.POST("/api/actions", s.createActionHandler)
	e.PUT("/api/actions/:code", s.updateActionHandler)
	e.DELETE("/api/actions/:code", s.deleteActionHandler)
	e.POST("/api/actions/:code/toggle", s.toggleActionHandler)

	// Action filters and commands
	e.POST("/api/actions/:code/filters", s.createFilterHandler)
	e.DELETE("/api/actions/:code/filters/:glob", s.deleteFilterHandler)
	e.POST("/api/actions/:code/command", s.saveCommandHandler)

	fmt.Printf("Starting file browser on http://localhost:%s\n", s.port)
	fmt.Printf("Browsing: %s\n", s.rootPath)
	return e.Start(":" + s.port)
}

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

func HTTPErrorHandler(err error, c echo.Context) {
	statusCode := http.StatusInternalServerError
	if httpErr, ok := err.(*echo.HTTPError); ok {
		statusCode = httpErr.Code
	}

	var renderErr error
	if c.Request().Header.Get("HX-Request") == "true" {
		c.Response().Header().Set("HX-Retarget", "body")
		c.Response().Header().Set("HX-Reswap", "beforeend")

		eventData := map[string]interface{}{
			"showToast": ToastData{
				Message: err.Error(),
				Type:    "error",
			},
		}

		event, _ := json.Marshal(eventData)

		c.Response().Header().Set("HX-Trigger", string(event))
	} else {
		c.Response().WriteHeader(statusCode)
		renderErr = pages.ErrorPage(err).Render(c.Response().Writer)
	}

	if renderErr != nil {
		_ = c.JSON(statusCode, err)
	}
}
