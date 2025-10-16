package metadata

import (
	"os"
	"time"

	"github.com/rwcarlsen/goexif/exif"
)

// ImageMetadata contains extracted EXIF data from an image
type ImageMetadata struct {
	CameraMake     string
	CameraModel    string
	DateTaken      *time.Time
	Width          int
	Height         int
	FocalLength    string
	FNumber        string
	ISO            string
	ExposureTime   string
	Flash          string
	Orientation    string
	Latitude       *float64
	Longitude      *float64
}

// ExtractExif extracts EXIF metadata from an image file
func ExtractExif(filepath string) (*ImageMetadata, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	x, err := exif.Decode(file)
	if err != nil {
		// No EXIF data or not supported
		return nil, err
	}

	meta := &ImageMetadata{}

	// Camera make and model
	if make, err := x.Get(exif.Make); err == nil {
		meta.CameraMake, _ = make.StringVal()
	}
	if model, err := x.Get(exif.Model); err == nil {
		meta.CameraModel, _ = model.StringVal()
	}

	// Date taken
	if tm, err := x.DateTime(); err == nil {
		meta.DateTaken = &tm
	}

	// Image dimensions
	if width, err := x.Get(exif.PixelXDimension); err == nil {
		if w, err := width.Int(0); err == nil {
			meta.Width = w
		}
	}
	if height, err := x.Get(exif.PixelYDimension); err == nil {
		if h, err := height.Int(0); err == nil {
			meta.Height = h
		}
	}

	// Focal length
	if focal, err := x.Get(exif.FocalLength); err == nil {
		if numer, denom, err := focal.Rat2(0); err == nil && denom != 0 {
			meta.FocalLength = formatRational(numer, denom, "mm")
		}
	}

	// F-number (aperture)
	if fnumber, err := x.Get(exif.FNumber); err == nil {
		if numer, denom, err := fnumber.Rat2(0); err == nil && denom != 0 {
			meta.FNumber = formatRational(numer, denom, "")
		}
	}

	// ISO
	if iso, err := x.Get(exif.ISOSpeedRatings); err == nil {
		if isoVal, err := iso.Int(0); err == nil {
			meta.ISO = formatInt(isoVal)
		}
	}

	// Exposure time
	if expTime, err := x.Get(exif.ExposureTime); err == nil {
		if numer, denom, err := expTime.Rat2(0); err == nil && denom != 0 {
			meta.ExposureTime = formatExposure(numer, denom)
		}
	}

	// Flash
	if flash, err := x.Get(exif.Flash); err == nil {
		if flashVal, err := flash.Int(0); err == nil {
			meta.Flash = formatFlash(flashVal)
		}
	}

	// Orientation
	if orient, err := x.Get(exif.Orientation); err == nil {
		if orientVal, err := orient.Int(0); err == nil {
			meta.Orientation = formatOrientation(orientVal)
		}
	}

	// GPS coordinates
	if lat, long, err := x.LatLong(); err == nil {
		meta.Latitude = &lat
		meta.Longitude = &long
	}

	return meta, nil
}

// Helper functions for formatting values

func formatRational(numer, denom int64, suffix string) string {
	if denom == 0 {
		return ""
	}
	val := float64(numer) / float64(denom)
	if suffix != "" {
		return formatFloat(val) + suffix
	}
	return "f/" + formatFloat(val)
}

func formatFloat(val float64) string {
	if val == float64(int(val)) {
		return formatInt(int(val))
	}
	return formatDecimal(val, 1)
}

func formatDecimal(val float64, decimals int) string {
	if decimals == 1 {
		return formatFloat1(val)
	}
	return formatFloat2(val)
}

func formatFloat1(val float64) string {
	return formatGeneric(val, "%.1f")
}

func formatFloat2(val float64) string {
	return formatGeneric(val, "%.2f")
}

func formatGeneric(val float64, format string) string {
	_ = format
	// Simple string formatting
	i := int(val * 10)
	whole := i / 10
	frac := i % 10
	if frac < 0 {
		frac = -frac
	}
	return formatInt(whole) + "." + formatInt(frac)
}

func formatInt(val int) string {
	if val == 0 {
		return "0"
	}
	negative := val < 0
	if negative {
		val = -val
	}
	
	digits := []byte{}
	for val > 0 {
		digits = append([]byte{byte('0' + (val % 10))}, digits...)
		val /= 10
	}
	
	if negative {
		return "-" + string(digits)
	}
	return string(digits)
}

func formatExposure(numer, denom int64) string {
	if denom == 0 {
		return ""
	}
	if numer == 1 {
		return "1/" + formatInt(int(denom)) + "s"
	}
	val := float64(numer) / float64(denom)
	return formatFloat(val) + "s"
}

func formatFlash(val int) string {
	fired := (val & 0x01) != 0
	if fired {
		return "Fired"
	}
	return "No Flash"
}

func formatOrientation(val int) string {
	orientations := map[int]string{
		1: "Normal",
		2: "Flipped Horizontal",
		3: "Rotated 180°",
		4: "Flipped Vertical",
		5: "Rotated 90° CW, Flipped",
		6: "Rotated 90° CW",
		7: "Rotated 90° CCW, Flipped",
		8: "Rotated 90° CCW",
	}
	if name, ok := orientations[val]; ok {
		return name
	}
	return ""
}
