package models

import "time"

// FileMetadata contains extracted metadata from images, videos, and other files
type FileMetadata struct {
	// Common fields
	DateTaken *time.Time // For images (EXIF) and videos (creation time)
	Width     int
	Height    int
	
	// Image-specific fields
	CameraMake   string
	CameraModel  string
	FocalLength  string
	FNumber      string
	ISO          string
	ExposureTime string
	Flash        string
	Orientation  string
	Latitude     *float64
	Longitude    *float64
	Lens         string
	
	// Video-specific fields
	Duration *time.Duration
}
