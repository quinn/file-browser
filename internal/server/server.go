package server

import (
	"fmt"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"quinn.io/file-browser/internal/db"
)

type Server struct {
	rootPath string
	port     string
	db       *db.DB
}

func New(rootPath, port string) (*Server, error) {
	// Initialize database
	database, err := db.New(rootPath)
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
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	e.GET("/", s.browseHandler)
	e.GET("/browse/*", s.browseHandler)
	e.GET("/download/*", s.downloadHandler)
	e.GET("/preview", s.previewHandler)

	// Actions page
	e.GET("/actions", s.actionsPageHandler)

	// Action queue API endpoints
	e.POST("/api/actions/enqueue", s.enqueueActionHandler)

	fmt.Printf("Starting file browser on http://localhost:%s\n", s.port)
	fmt.Printf("Browsing: %s\n", s.rootPath)
	return e.Start(":" + s.port)
}
