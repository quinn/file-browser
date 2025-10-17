package models

import "time"

// ImageMetadata contains extracted EXIF data from an image
type ImageMetadata struct {
	CameraMake   string
	CameraModel  string
	DateTaken    *time.Time
	Width        int
	Height       int
	FocalLength  string
	FNumber      string
	ISO          string
	ExposureTime string
	Flash        string
	Orientation  string
	Latitude     *float64
	Longitude    *float64
}
