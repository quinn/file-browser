package metadata

import (
	"bytes"
	"encoding/binary"
	"os"
	"time"

	mp4 "github.com/abema/go-mp4"
	"quinn.io/file-browser/internal/models"
)

// QuickTime/MP4 times are seconds since 1904-01-01 UTC.
var qtEpoch = time.Date(1904, 1, 1, 0, 0, 0, 0, time.UTC)

// VideoMetadata represents metadata extracted from video files
type VideoMetadata struct {
	CreationTime time.Time
	Duration     time.Duration
	Width        int
	Height       int
	Tags         map[string]string
}

// ExtractVideoMetadata extracts metadata from MP4/MOV files
func ExtractVideoMetadata(path string) (*models.FileMetadata, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	// Probe the MP4/MOV file
	info, err := mp4.Probe(f)
	if err != nil {
		return nil, err
	}

	meta := &models.FileMetadata{}

	// Extract duration from first video track
	if len(info.Tracks) > 0 {
		for _, track := range info.Tracks {
			// Look for video track (has AVC info)
			if track.AVC != nil {
				// Calculate duration
				if track.Duration > 0 && track.Timescale > 0 {
					duration := time.Duration(track.Duration) * time.Second / time.Duration(track.Timescale)
					meta.Duration = &duration
				}
				break
			}
		}
	}

	// Note: Width, Height, and CreationTime require parsing additional boxes
	// For now, we'll just extract duration which is readily available
	
	return meta, nil
}

// Minimal ILST parser for common atoms & Apple freeform
func parseIlst(out map[string]string, payload []byte) {
	r := bytes.NewReader(payload)
	for r.Len() > 8 {
		// Child atom: [size(4)][type(4)]...[data]
		var size uint32
		if err := binary.Read(r, binary.BigEndian, &size); err != nil {
			return
		}
		if size < 8 || uint64(size) > uint64(r.Len()+8) {
			return
		}
		typ := make([]byte, 4)
		if _, err := r.Read(typ); err != nil {
			return
		}
		rest := make([]byte, int(size)-8)
		if _, err := r.Read(rest); err != nil {
			return
		}
		key := string(typ) // e.g., "©nam", "©ART", "©day", "----"
		if key == "----" {
			parseFreeForm(out, rest) // may contain com.apple.quicktime.* keys
		} else {
			// Inside is a 'data' box
			if v := readDataBox(rest); v != "" {
				out[key] = v
			}
		}
	}
}

// Extract UTF-8 text payload from a 'data' box (type 'data')
func readDataBox(b []byte) string {
	if len(b) < 16 {
		return ""
	}
	// Walk nested boxes
	rd := bytes.NewReader(b)
	for rd.Len() >= 8 {
		var sz uint32
		if err := binary.Read(rd, binary.BigEndian, &sz); err != nil {
			return ""
		}
		if sz < 8 || int(sz) > rd.Len()+8 {
			return ""
		}
		typ := make([]byte, 4)
		if _, err := rd.Read(typ); err != nil {
			return ""
		}
		body := make([]byte, int(sz)-8)
		if _, err := rd.Read(body); err != nil {
			return ""
		}
		if string(typ) == "data" {
			if len(body) < 8 {
				return ""
			}
			// body[0:4]=version/flags, body[4:8]=datatype, body[8:]=payload
			return string(bytes.Trim(body[8:], "\x00"))
		}
	}
	return ""
}

// Parse '----' freeform: mean/name/data — used by Apple to store keys like
// com.apple.quicktime.location.ISO6709 and com.apple.quicktime.creationdate.
func parseFreeForm(out map[string]string, b []byte) {
	var mean, name, data string
	rd := bytes.NewReader(b)
	for rd.Len() >= 8 {
		var sz uint32
		if err := binary.Read(rd, binary.BigEndian, &sz); err != nil {
			break
		}
		if sz < 8 || int(sz) > rd.Len()+8 {
			break
		}
		typ := make([]byte, 4)
		if _, err := rd.Read(typ); err != nil {
			break
		}
		body := make([]byte, int(sz)-8)
		if _, err := rd.Read(body); err != nil {
			break
		}
		switch string(typ) {
		case "mean":
			// skip 4 bytes (version/flags), rest is mean string
			if len(body) > 4 {
				mean = string(body[4:])
			}
		case "name":
			if len(body) > 4 {
				name = string(body[4:])
			}
		case "data":
			if len(body) > 8 {
				data = string(bytes.Trim(body[8:], "\x00"))
			}
		}
	}
	if mean != "" && name != "" && data != "" {
		out[mean+":"+name] = data
		// Normalize a few popular ones
		if mean == "com.apple.quicktime" && name == "location.ISO6709" {
			out["GPS.ISO6709"] = data // e.g., +37.3316-122.0308+000.0/
		}
		if mean == "com.apple.quicktime" && name == "creationdate" {
			out["CreationDate"] = data
		}
	}
}
