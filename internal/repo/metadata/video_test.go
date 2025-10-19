package metadata

import (
	"testing"
	"time"
)

func TestExtractVideoMetadata(t *testing.T) {
	// Test with the fixture MOV file
	meta, err := ExtractVideoMetadata("../../../test/fixtures/IMG_3294.MOV")
	if err != nil {
		t.Fatalf("Failed to extract metadata: %v", err)
	}

	// Check duration (should be around 4.67 seconds)
	if meta.Duration == nil {
		t.Error("Duration should not be nil")
	} else {
		duration := *meta.Duration
		expected := 4 * time.Second
		if duration < expected || duration > expected+time.Second {
			t.Errorf("Duration = %v, want approximately %v", duration, expected)
		}
		t.Logf("Duration: %v", duration)
	}

	// Check dimensions (should be 1920x1080)
	if meta.Width != 1920 {
		t.Errorf("Width = %d, want 1920", meta.Width)
	}
	if meta.Height != 1080 {
		t.Errorf("Height = %d, want 1080", meta.Height)
	}
	t.Logf("Dimensions: %dx%d", meta.Width, meta.Height)

	// Check creation date
	if meta.DateTaken == nil {
		t.Error("DateTaken should not be nil")
	} else {
		t.Logf("Creation Date: %v", *meta.DateTaken)
	}

	// Check camera info (iPhone XS)
	if meta.CameraMake != "" {
		t.Logf("Camera Make: %s", meta.CameraMake)
	} else {
		t.Log("Note: Camera Make not extracted (may require meta/ilst parsing)")
	}
	
	if meta.CameraModel != "" {
		t.Logf("Camera Model: %s", meta.CameraModel)
	} else {
		t.Log("Note: Camera Model not extracted (may require meta/ilst parsing)")
	}
}
