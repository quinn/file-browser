package server

import (
	"fmt"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type Server struct {
	rootPath string
	port     string
}

func New(rootPath, port string) *Server {
	return &Server{
		rootPath: rootPath,
		port:     port,
	}
}

func (s *Server) Start() error {
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	e.GET("/", s.browseHandler)
	e.GET("/browse/*", s.browseHandler)
	e.GET("/download/*", s.downloadHandler)
	e.GET("/preview", s.previewHandler)

	fmt.Printf("Starting file browser on http://localhost:%s\n", s.port)
	fmt.Printf("Browsing: %s\n", s.rootPath)
	return e.Start(":" + s.port)
}
