package metadata

import (
	"fmt"
	"os"

	"github.com/evanoberholster/imagemeta"
	"quinn.io/file-browser/internal/models"
)

// ExtractHEIC extracts metadata from HEIC/HEIF files using imagemeta library
func ExtractHEIC(filepath string) (*models.FileMetadata, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Parse HEIC file
	e, err := imagemeta.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("failed to decode HEIC metadata: %w", err)
	}

	metadata := &models.FileMetadata{}

	// Extract camera information
	if e.Make != "" {
		metadata.CameraMake = e.Make
	}
	if e.Model != "" {
		metadata.CameraModel = e.Model
	}

	// Extract date taken
	dt := e.DateTimeOriginal()
	if !dt.IsZero() {
		metadata.DateTaken = &dt
	} else {
		// Fall back to CreateDate if DateTimeOriginal is not available
		dt = e.CreateDate()
		if !dt.IsZero() {
			metadata.DateTaken = &dt
		}
	}

	// Extract dimensions
	if e.ImageWidth > 0 {
		metadata.Width = int(e.ImageWidth)
	}
	if e.ImageHeight > 0 {
		metadata.Height = int(e.ImageHeight)
	}

	// Extract camera settings
	if e.FocalLength > 0 {
		metadata.FocalLength = fmt.Sprintf("%.0fmm", float32(e.FocalLength))
	}

	if e.FNumber > 0 {
		metadata.FNumber = fmt.Sprintf("f/%.1f", float32(e.FNumber))
	}

	if e.ISOSpeed > 0 {
		metadata.ISO = formatInt(int(e.ISOSpeed))
	}

	if e.ExposureTime > 0 {
		expTime := float32(e.ExposureTime)
		if expTime >= 1 {
			metadata.ExposureTime = fmt.Sprintf("%.1fs", expTime)
		} else {
			// Convert to fraction
			denom := int(1.0 / expTime)
			metadata.ExposureTime = fmt.Sprintf("1/%ds", denom)
		}
	}

	// Extract GPS coordinates
	lat := e.GPS.Latitude()
	long := e.GPS.Longitude()
	if lat != 0 || long != 0 {
		latFloat := float64(lat)
		longFloat := float64(long)
		metadata.Latitude = &latFloat
		metadata.Longitude = &longFloat
	}

	// Extract lens information
	if e.LensModel != "" {
		metadata.Lens = e.LensModel
	}

	return metadata, nil
}
