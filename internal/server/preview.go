package server

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	fitz "github.com/gen2brain/go-fitz"
	raw "github.com/inokone/golibraw"
	resvg "github.com/kanrichan/resvg-go"
	"github.com/labstack/echo/v4"
	_ "github.com/oov/psd"
	_ "golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

func (s *Server) previewHandler(c echo.Context) error {
	// Get validated path from middleware
	absPath := c.Get("absPath").(string)
	info := c.Get("info").(os.FileInfo)

	if info.IsDir() {
		return fmt.Errorf("cannot preview directory")
	}

	// Check if file is an image
	ext := strings.ToLower(filepath.Ext(absPath))
	if !isImageExtension(ext) {
		return c.String(http.StatusBadRequest, "File is not an image")
	}

	// Decode image based on file type
	var img image.Image
	var err error
	switch ext {
	case ".psd":
		img, err = decodePSD(absPath)
	case ".svg":
		img, err = decodeSVG(absPath)
	case ".pdf":
		img, err = decodePDF(absPath)
	case ".ai":
		img, err = decodeAI(absPath)
	case ".crw":
		img, err = decodeCRW(absPath)
	case ".mp4", ".mov":
		img, err = decodeVideo(absPath)
	case ".heic":
		img, err = decodeHEIC(absPath)
	case ".tif", ".tiff":
		img, err = decodeTIFF(absPath)
	default:
		// Standard image formats (jpg, png, gif, webp, bmp)
		file, ferr := os.Open(absPath)
		if ferr != nil {
			return c.String(http.StatusInternalServerError, "Error opening file")
		}
		defer file.Close()
		img, _, err = image.Decode(file)
	}

	if err != nil {
		return c.String(http.StatusInternalServerError, "Error decoding image: "+err.Error())
	}

	// Generate thumbnail
	thumbnailSizeStr := c.QueryParam("s")
	thumbnailSize, err := strconv.Atoi(thumbnailSizeStr)
	if err != nil {
		return err
	}
	thumbnail := createThumbnail(img, thumbnailSize)

	c.Response().Header().Set("Content-Type", "image/png")
	// Cache for 1 year with immutable flag - browser will not revalidate
	c.Response().Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	c.Response().WriteHeader(http.StatusOK)

	return png.Encode(c.Response().Writer, thumbnail)
}

func isImageExtension(ext string) bool {
	imageExtensions := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".gif":  true,
		".bmp":  true,
		".webp": true,
		".psd":  true,
		".svg":  true,
		".pdf":  true,
		".ai":   true,
		".crw":  true,
		".heic": true,
		".tif":  true,
		".tiff": true,
		".mp4":  true,
		".mov":  true,
	}
	return imageExtensions[ext]
}

// decodePSD decodes a PSD file and returns the flattened image
// Uses the standard image.Decode since oov/psd registers as an image decoder
func decodePSD(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// oov/psd registers itself with image package, so we can use standard Decode
	img, _, err := image.Decode(file)
	if err != nil {
		return nil, err
	}

	return img, nil
}

// decodeSVG decodes an SVG file and returns a rasterized image
func decodeSVG(path string) (image.Image, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// Initialize resvg context and renderer
	ctx, err := resvg.NewContext(context.Background())
	if err != nil {
		return nil, err
	}
	defer ctx.Close()

	renderer, err := ctx.NewRenderer()
	if err != nil {
		return nil, err
	}
	defer renderer.Close()

	// Render SVG at higher resolution for better quality (returns PNG bytes)
	const renderSize = 1024
	pngBytes, err := renderer.RenderWithSize(data, renderSize, renderSize)
	if err != nil {
		return nil, err
	}

	// Decode PNG bytes into image.Image
	img, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		return nil, err
	}

	return img, nil
}

// decodePDF decodes the first page of a PDF file and returns it as an image
func decodePDF(path string) (image.Image, error) {
	doc, err := fitz.New(path)
	if err != nil {
		return nil, err
	}
	defer doc.Close()

	if doc.NumPage() == 0 {
		return nil, image.ErrFormat
	}

	// Render first page at 2x scale for better quality
	img, err := doc.ImageDPI(0, 144)
	if err != nil {
		return nil, err
	}

	return img, nil
}

// decodeAI decodes an Adobe Illustrator file
// AI files can be PDF-compatible or PostScript-flavored
func decodeAI(path string) (image.Image, error) {
	// Sniff the file to determine format
	kind, err := sniffAIFormat(path)
	if err != nil {
		return nil, err
	}

	// PDF-compatible AI files can use the PDF decoder
	if kind == "pdf" {
		return decodePDF(path)
	}

	// PostScript-flavored AI files need Ghostscript
	if kind == "ps" {
		return decodePostScript(path)
	}

	// Unknown format - try PDF first as fallback
	img, err := decodePDF(path)
	if err != nil {
		// If PDF fails, try PostScript
		return decodePostScript(path)
	}
	return img, nil
}

// sniffAIFormat detects if an AI file is PDF-compatible or PostScript
func sniffAIFormat(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	// Read first 5 bytes to detect format
	buf := make([]byte, 5)
	if _, err := io.ReadFull(file, buf); err != nil {
		return "", err
	}

	header := string(buf)
	switch {
	case strings.HasPrefix(header, "%PDF-"):
		return "pdf", nil
	case strings.HasPrefix(header, "%!PS-"):
		return "ps", nil
	default:
		return "unknown", nil
	}
}

// decodePostScript decodes PostScript/EPS files using Ghostscript via shell command
func decodePostScript(path string) (image.Image, error) {
	// Create temporary output file for PNG
	tmpFile, err := os.CreateTemp("", "gs-render-*.png")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	tmpFile.Close()
	defer os.Remove(tmpPath)

	// Run Ghostscript command to render PostScript to PNG
	cmd := exec.Command("gs",
		"-dSAFER",         // security
		"-dBATCH",         // exit after processing
		"-dNOPAUSE",       // don't pause between pages
		"-dQUIET",         // minimize output
		"-sDEVICE=png16m", // 24-bit RGB PNG
		"-r144",           // 144 DPI for quality
		"-dFirstPage=1",   // only first page
		"-dLastPage=1",    // only first page
		fmt.Sprintf("-sOutputFile=%s", tmpPath),
		path,
	)

	// Capture stderr for error reporting
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	// Run the command
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("ghostscript command failed: %w (stderr: %s)", err, stderr.String())
	}

	// Read the generated PNG
	imgFile, err := os.Open(tmpPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open rendered image: %w", err)
	}
	defer imgFile.Close()

	img, err := png.Decode(imgFile)
	if err != nil {
		return nil, fmt.Errorf("failed to decode rendered PNG: %w", err)
	}

	return img, nil
}

// decodeCRW decodes Canon Raw (CRW) files using LibRaw
func decodeCRW(path string) (image.Image, error) {
	// Try to extract embedded thumbnail first (faster)
	// Create temporary file for thumbnail
	tmpFile, err := os.CreateTemp("", "crw-thumb-*.jpg")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	tmpFile.Close()
	defer os.Remove(tmpPath)

	// Try extracting the embedded thumbnail
	err = raw.ExtractThumbnail(path, tmpPath)
	if err == nil {
		// Successfully extracted thumbnail, decode it
		thumbFile, err := os.Open(tmpPath)
		if err == nil {
			defer thumbFile.Close()
			img, _, err := image.Decode(thumbFile)
			if err == nil {
				return img, nil
			}
		}
	}

	// If thumbnail extraction failed, do full RAW processing
	img, err := raw.ImportRaw(path)
	if err != nil {
		return nil, fmt.Errorf("failed to import RAW file: %w", err)
	}

	return img, nil
}

// decodeVideo extracts the first frame from MP4/MOV video files using ffmpeg
func decodeVideo(path string) (image.Image, error) {
	// Create temporary output file for frame
	tmpFile, err := os.CreateTemp("", "video-frame-*.jpg")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	tmpFile.Close()
	defer os.Remove(tmpPath)

	// Use ffmpeg to extract first frame
	// -i: input file
	// -vframes 1: extract only 1 frame
	// -q:v 2: high quality (scale 2-31, lower is better)
	// -y: overwrite output file
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "ffmpeg",
		"-i", path,
		"-vframes", "1",
		"-q:v", "2",
		"-f", "image2",
		"-y",
		tmpPath,
	)

	// Capture stderr for error reporting
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	// Run the command
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("ffmpeg command failed: %w (stderr: %s)", err, stderr.String())
	}

	// Read the generated frame
	frameFile, err := os.Open(tmpPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open extracted frame: %w", err)
	}
	defer frameFile.Close()

	// Decode the frame
	img, _, err := image.Decode(frameFile)
	if err != nil {
		return nil, fmt.Errorf("failed to decode frame: %w", err)
	}

	return img, nil
}

// decodeHEIC decodes HEIC/HEIF image files using ImageMagick
func decodeHEIC(path string) (image.Image, error) {
	// Create temporary output file for converted image
	tmpFile, err := os.CreateTemp("", "heic-convert-*.jpg")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	tmpFile.Close()
	defer os.Remove(tmpPath)

	// Use ImageMagick's convert command to convert HEIC to JPEG
	// ImageMagick has better HEIC support than ffmpeg in most installations
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "convert",
		path,
		"-quality", "85",
		tmpPath,
	)

	// Capture stderr for error reporting
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	// Run the command
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("ImageMagick convert command failed: %w (stderr: %s)", err, stderr.String())
	}

	// Read the converted image
	imgFile, err := os.Open(tmpPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open converted image: %w", err)
	}
	defer imgFile.Close()

	// Decode the image
	img, _, err := image.Decode(imgFile)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	return img, nil
}

// decodeTIFF decodes TIFF image files using ffmpeg (in case Go's built-in decoder fails)
func decodeTIFF(path string) (image.Image, error) {
	// Try standard Go decoder first (golang.org/x/image/tiff should be imported)
	file, err := os.Open(path)
	if err == nil {
		defer file.Close()
		img, _, err := image.Decode(file)
		if err == nil {
			return img, nil
		}
	}

	// If standard decoder fails, fall back to ffmpeg
	tmpFile, err := os.CreateTemp("", "tiff-convert-*.jpg")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	tmpFile.Close()
	defer os.Remove(tmpPath)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "ffmpeg",
		"-i", path,
		"-q:v", "2",
		"-y",
		tmpPath,
	)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("ffmpeg command failed: %w (stderr: %s)", err, stderr.String())
	}

	imgFile, err := os.Open(tmpPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open converted image: %w", err)
	}
	defer imgFile.Close()

	img, _, err := image.Decode(imgFile)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	return img, nil
}

func createThumbnail(img image.Image, maxSize int) image.Image {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Calculate new dimensions maintaining aspect ratio
	var newWidth, newHeight int
	if width > height {
		newWidth = maxSize
		newHeight = (height * maxSize) / width
	} else {
		newHeight = maxSize
		newWidth = (width * maxSize) / height
	}

	// Create thumbnail
	thumbnail := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))
	draw.CatmullRom.Scale(thumbnail, thumbnail.Bounds(), img, bounds, draw.Over, nil)

	return thumbnail
}
