package main

import (
	"fmt"
	"os"
	"path/filepath"

	"quinn.io/file-browser/internal/server"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: file-browser <path>")
		os.Exit(1)
	}

	rootPath, err := filepath.Abs(os.Args[1])
	if err != nil {
		fmt.Printf("Error resolving path: %v\n", err)
		os.Exit(1)
	}

	info, err := os.Stat(rootPath)
	if err != nil {
		fmt.Printf("Error accessing path: %v\n", err)
		os.Exit(1)
	}

	if !info.IsDir() {
		fmt.Println("Path must be a directory")
		os.Exit(1)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv, err := server.New(rootPath, port)
	if err != nil {
		fmt.Printf("Error creating server: %v\n", err)
		os.Exit(1)
	}
	
	if err := srv.Start(); err != nil {
		fmt.Printf("Error starting server: %v\n", err)
		os.Exit(1)
	}
}
