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

	meta := &models.FileMetadata{}
	tags := make(map[string]string)

	// Walk through all boxes in the MP4/MOV file
	_, err = mp4.ReadBoxStructure(f, func(h *mp4.ReadHandle) (interface{}, error) {
		boxType := h.BoxInfo.Type.String()
		
		switch boxType {
		case "mvhd":
			// Movie header - contains creation time and duration
			box, _, err := h.ReadPayload()
			if err != nil {
				return nil, err
			}
			if mvhd, ok := box.(*mp4.Mvhd); ok {
				// Extract creation time
				var creationSec uint64
				if mvhd.GetVersion() == 0 {
					creationSec = uint64(mvhd.CreationTimeV0)
				} else {
					creationSec = mvhd.CreationTimeV1
				}
				if creationSec > 0 {
					creationTime := qtEpoch.Add(time.Duration(creationSec) * time.Second)
					meta.DateTaken = &creationTime
				}
				
				// Extract duration
				var durationUnits uint64
				if mvhd.GetVersion() == 0 {
					durationUnits = uint64(mvhd.DurationV0)
				} else {
					durationUnits = mvhd.DurationV1
				}
				if mvhd.Timescale > 0 && durationUnits > 0 {
					duration := time.Duration(durationUnits) * time.Second / time.Duration(mvhd.Timescale)
					meta.Duration = &duration
				}
			}
			
		case "tkhd":
			// Track header - contains width and height
			box, _, err := h.ReadPayload()
			if err != nil {
				return nil, err
			}
			if tkhd, ok := box.(*mp4.Tkhd); ok {
				// Width and height are stored as 16.16 fixed point numbers
				// Only set if not already set (to get first video track)
				if meta.Width == 0 && tkhd.Width > 0 {
					meta.Width = int(tkhd.Width >> 16)
				}
				if meta.Height == 0 && tkhd.Height > 0 {
					meta.Height = int(tkhd.Height >> 16)
				}
			}
			
		case "meta":
			// Metadata container - read raw data to parse tags
			var buf bytes.Buffer
			if _, err := h.ReadData(&buf); err == nil {
				parseMetaBox(tags, buf.Bytes())
			}
			// Always expand meta boxes to check for keys/ilst
			_, err := h.Expand()
			return nil, err
			
		case "keys":
			// QuickTime metadata keys - used by iPhones
			var buf bytes.Buffer
			if _, err := h.ReadData(&buf); err == nil {
				parseKeysBox(tags, buf.Bytes())
			}
			
		case "ilst":
			// iTunes-style metadata list
			var buf bytes.Buffer
			if _, err := h.ReadData(&buf); err == nil {
				parseIlstWithKeys(tags, buf.Bytes())
			}
			
		case "moov", "udta", "trak", "mdia":
			// Container boxes - expand to read children
			_, err := h.Expand()
			return nil, err
		}
		
		return nil, nil
	})
	
	if err != nil {
		return nil, err
	}

	// Extract camera info from parsed tags
	// Try QuickTime keys first (used by iPhones)
	if make, ok := tags["make"]; ok {
		meta.CameraMake = make
	} else if make, ok := tags["©mak"]; ok {
		meta.CameraMake = make
	}
	
	if model, ok := tags["model"]; ok {
		meta.CameraModel = model
	} else if model, ok := tags["©mod"]; ok {
		meta.CameraModel = model
	}
	
	if software, ok := tags["software"]; ok {
		// Store software info (could add to model if needed)
		_ = software
	} else if software, ok := tags["©swr"]; ok {
		_ = software
	}

	return meta, nil
}

// keysMap stores the mapping from numeric indices to metadata key names
var keysMap = make(map[uint32]string)

// parseKeysBox parses the QuickTime metadata keys box
func parseKeysBox(tags map[string]string, data []byte) {
	if len(data) < 8 {
		return
	}
	
	r := bytes.NewReader(data)
	
	// Skip version/flags (4 bytes)
	var versionFlags uint32
	if err := binary.Read(r, binary.BigEndian, &versionFlags); err != nil {
		return
	}
	
	// Read entry count
	var entryCount uint32
	if err := binary.Read(r, binary.BigEndian, &entryCount); err != nil {
		return
	}
	
	// Read each key entry
	for i := uint32(0); i < entryCount && r.Len() >= 8; i++ {
		var keySize uint32
		if err := binary.Read(r, binary.BigEndian, &keySize); err != nil {
			return
		}
		
		if keySize < 8 || uint64(keySize) > uint64(r.Len()+4) {
			return
		}
		
		// Read key namespace (4 bytes)
		namespace := make([]byte, 4)
		if _, err := r.Read(namespace); err != nil {
			return
		}
		
		// Read key value
		keyValue := make([]byte, keySize-8)
		if _, err := r.Read(keyValue); err != nil {
			return
		}
		
		// Map index (1-based) to key name
		keyName := string(keyValue)
		keysMap[i+1] = keyName
	}
}

// parseIlstWithKeys parses ilst box using the keys mapping
func parseIlstWithKeys(tags map[string]string, data []byte) {
	r := bytes.NewReader(data)
	
	for r.Len() >= 8 {
		var size uint32
		if err := binary.Read(r, binary.BigEndian, &size); err != nil {
			return
		}
		if size < 8 || uint64(size) > uint64(r.Len()+4) {
			return
		}
		
		// Read the index/type (4 bytes as uint32)
		var indexBytes uint32
		if err := binary.Read(r, binary.BigEndian, &indexBytes); err != nil {
			return
		}
		
		// Read the data
		dataSize := int(size) - 8
		itemData := make([]byte, dataSize)
		if _, err := r.Read(itemData); err != nil {
			return
		}
		
		// Look up the key name from the index
		if keyName, ok := keysMap[indexBytes]; ok {
			// Extract the value from the data box
			value := readDataBox(itemData)
			if value != "" {
				tags[keyName] = value
				
				// Map common QuickTime keys to our standard keys
				switch keyName {
				case "com.apple.quicktime.make":
					tags["make"] = value
				case "com.apple.quicktime.model":
					tags["model"] = value
				case "com.apple.quicktime.software":
					tags["software"] = value
				}
			}
		}
	}
}

// parseMetaBox parses the meta box to extract metadata tags
func parseMetaBox(tags map[string]string, data []byte) {
	if len(data) < 8 {
		return
	}
	
	// Meta box has version/flags at start
	r := bytes.NewReader(data[4:]) // Skip version/flags
	
	// Look for hdlr and keys/ilst boxes within meta
	for r.Len() >= 8 {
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
		
		bodySize := int(size) - 8
		body := make([]byte, bodySize)
		if _, err := r.Read(body); err != nil {
			return
		}
		
		typeStr := string(typ)
		if typeStr == "ilst" {
			parseIlst(tags, body)
		}
	}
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
