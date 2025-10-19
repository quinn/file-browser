package metadata

import (
	"fmt"
	"time"

	raw "github.com/inokone/golibraw"
	"quinn.io/file-browser/internal/models"
)

// ExtractCRW extracts metadata from Canon RAW (CRW) files using libraw
func ExtractCRW(filepath string) (*models.FileMetadata, error) {
	rawMetadata, err := raw.ExtractMetadata(filepath)
	if err != nil {
		return nil, err
	}

	meta := &models.FileMetadata{
		CameraMake:  rawMetadata.Camera.Make,
		CameraModel: rawMetadata.Camera.Model,
		Width:       rawMetadata.Width,
		Height:      rawMetadata.Height,
		ISO:         formatInt(rawMetadata.ISO),
	}

	// Convert timestamp to time.Time if available
	if rawMetadata.Timestamp > 0 {
		t := time.Unix(rawMetadata.Timestamp, 0)
		meta.DateTaken = &t
	}

	// Format aperture (f-number)
	if rawMetadata.Aperture > 0 {
		meta.FNumber = fmt.Sprintf("f/%.1f", rawMetadata.Aperture)
	}

	// Format shutter speed (exposure time)
	if rawMetadata.Shutter > 0 {
		if rawMetadata.Shutter >= 1 {
			meta.ExposureTime = fmt.Sprintf("%.1fs", rawMetadata.Shutter)
		} else {
			// Convert to fraction (e.g., 1/250s)
			denominator := int(1.0 / rawMetadata.Shutter)
			meta.ExposureTime = fmt.Sprintf("1/%ds", denominator)
		}
	}

	// Add lens information if available
	if rawMetadata.Lens.Model != "" {
		meta.Lens = rawMetadata.Lens.Model
		// Store focal length info in FocalLength field
		if rawMetadata.Lens.MinFocal > 0 && rawMetadata.Lens.MaxFocal > 0 {
			if rawMetadata.Lens.MinFocal == rawMetadata.Lens.MaxFocal {
				meta.FocalLength = fmt.Sprintf("%.0fmm", rawMetadata.Lens.MinFocal)
			} else {
				meta.FocalLength = fmt.Sprintf("%.0f-%.0fmm", rawMetadata.Lens.MinFocal, rawMetadata.Lens.MaxFocal)
			}
		}
	}

	return meta, nil
}
