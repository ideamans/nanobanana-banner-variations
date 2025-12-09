package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"log"
	"mime"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/nfnt/resize"
	"google.golang.org/genai"
)

var model = "gemini-3-pro-image-preview"

type Stats struct {
	RequestedSize       string  `json:"requested_size"`
	RequestedWidth      int     `json:"requested_width"`
	RequestedHeight     int     `json:"requested_height"`
	RequestedAspect     float64 `json:"requested_aspect_ratio"`
	OriginalWidth       int     `json:"original_width"`
	OriginalHeight      int     `json:"original_height"`
	OriginalSize        string  `json:"original_size"`
	OriginalAspect      float64 `json:"original_aspect_ratio"`
	AspectDiff          float64 `json:"aspect_ratio_diff"`
	FinalWidth          int     `json:"final_width"`
	FinalHeight         int     `json:"final_height"`
	FinalSize           string  `json:"final_size"`
	FileSize            int     `json:"file_size_bytes"`
	MimeType            string  `json:"mime_type"`
	PromptTokens        int32   `json:"prompt_tokens"`
	CandidateTokens     int32   `json:"candidate_tokens"`
	TotalTokens         int32   `json:"total_tokens"`
	DurationMs          int64   `json:"duration_ms"`
	OutputFile          string  `json:"output_file"`
}

func loadFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", path, err)
	}
	return data, nil
}

func parseSize(size string) (int, int, error) {
	parts := strings.Split(strings.ToLower(size), "x")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid size format: %s", size)
	}
	width, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid width: %s", parts[0])
	}
	height, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid height: %s", parts[1])
	}
	return width, height, nil
}

func aspectRatio(width, height int) float64 {
	if height == 0 {
		return 0
	}
	return float64(width) / float64(height)
}

// resizeAndCrop resizes the image to fit the target size, then crops to exact dimensions
func resizeAndCrop(img image.Image, targetWidth, targetHeight int) image.Image {
	srcBounds := img.Bounds()
	srcWidth := srcBounds.Dx()
	srcHeight := srcBounds.Dy()

	// Calculate scaling factor to cover the target area
	scaleW := float64(targetWidth) / float64(srcWidth)
	scaleH := float64(targetHeight) / float64(srcHeight)

	// Use the larger scale to ensure the image covers the target area
	scale := scaleW
	if scaleH > scaleW {
		scale = scaleH
	}

	// Calculate new dimensions after scaling
	newWidth := uint(float64(srcWidth) * scale)
	newHeight := uint(float64(srcHeight) * scale)

	// Resize the image
	resized := resize.Resize(newWidth, newHeight, img, resize.Lanczos3)

	// Calculate crop offsets (center crop)
	resizedBounds := resized.Bounds()
	offsetX := (resizedBounds.Dx() - targetWidth) / 2
	offsetY := (resizedBounds.Dy() - targetHeight) / 2

	// Create cropped image
	cropped := image.NewRGBA(image.Rect(0, 0, targetWidth, targetHeight))
	for y := 0; y < targetHeight; y++ {
		for x := 0; x < targetWidth; x++ {
			cropped.Set(x, y, resized.At(x+offsetX, y+offsetY))
		}
	}

	return cropped
}

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintf(os.Stderr, "Usage: %s <command> <size> <output>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Example: %s banner 160x600 banner-160x600.jpg\n", os.Args[0])
		os.Exit(1)
	}

	command := os.Args[1]
	size := os.Args[2]
	output := os.Args[3]

	if command != "banner" {
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
		os.Exit(1)
	}

	// Parse requested size
	reqWidth, reqHeight, err := parseSize(size)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid size: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()

	client, err := genai.NewClient(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	// Load spec.yml
	specData, err := loadFile("spec.yml")
	if err != nil {
		log.Fatal(err)
	}

	// Load background image
	bgData, err := loadFile("banner-background.jpg")
	if err != nil {
		log.Fatal(err)
	}

	// Load creative example
	exData, err := loadFile("creative-example.jpg")
	if err != nil {
		log.Fatal(err)
	}

	// Build contents - single turn with all context
	contents := []*genai.Content{
		{
			Role: "user",
			Parts: []*genai.Part{
				genai.NewPartFromText(fmt.Sprintf(`以下はバナー広告の仕様です（YAML形式）:

%s

以下は背景画像です:`, string(specData))),
				genai.NewPartFromBytes(bgData, "image/jpeg"),
				genai.NewPartFromText("以下は作例です:"),
				genai.NewPartFromBytes(exData, "image/jpeg"),
				genai.NewPartFromText(fmt.Sprintf(`上記の仕様、背景画像、作例を参考に、%s のバナー画像を生成してください。`, size)),
			},
		},
	}

	config := &genai.GenerateContentConfig{
		ResponseModalities: []string{
			"IMAGE",
			"TEXT",
		},
		ImageConfig: &genai.ImageConfig{
			ImageSize: "1K",
		},
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{
				genai.NewPartFromText("ユーザーの指示した解像度のバナー画像を作成してください。**バナー画像であるため、解像度の順守は最重要ポイントです。必ず守ってください**"),
			},
		},
	}

	startTime := time.Now()

	stats := Stats{
		RequestedSize:   size,
		RequestedWidth:  reqWidth,
		RequestedHeight: reqHeight,
		RequestedAspect: aspectRatio(reqWidth, reqHeight),
		OutputFile:      output,
	}

	for result, err := range client.Models.GenerateContentStream(ctx, model, contents, config) {
		if err != nil {
			log.Fatal(err)
		}

		// Collect usage metadata
		if result.UsageMetadata != nil {
			stats.PromptTokens = result.UsageMetadata.PromptTokenCount
			stats.CandidateTokens = result.UsageMetadata.CandidatesTokenCount
			stats.TotalTokens = result.UsageMetadata.TotalTokenCount
		}

		if len(result.Candidates) == 0 || result.Candidates[0].Content == nil || len(result.Candidates[0].Content.Parts) == 0 {
			continue
		}

		parts := result.Candidates[0].Content.Parts
		for _, part := range parts {
			if part.InlineData != nil {
				mimeType := part.InlineData.MIMEType
				if mimeType == "" {
					mimeType = "image/jpeg"
				}
				stats.MimeType = mimeType

				imageData := part.InlineData.Data

				// Decode original image
				img, _, err := image.Decode(bytes.NewReader(imageData))
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error decoding image: %v\n", err)
					os.Exit(1)
				}

				// Record original dimensions
				origBounds := img.Bounds()
				stats.OriginalWidth = origBounds.Dx()
				stats.OriginalHeight = origBounds.Dy()
				stats.OriginalSize = fmt.Sprintf("%dx%d", stats.OriginalWidth, stats.OriginalHeight)
				stats.OriginalAspect = aspectRatio(stats.OriginalWidth, stats.OriginalHeight)
				stats.AspectDiff = stats.OriginalAspect - stats.RequestedAspect

				// Resize and crop to target dimensions
				finalImg := resizeAndCrop(img, reqWidth, reqHeight)

				// Record final dimensions
				finalBounds := finalImg.Bounds()
				stats.FinalWidth = finalBounds.Dx()
				stats.FinalHeight = finalBounds.Dy()
				stats.FinalSize = fmt.Sprintf("%dx%d", stats.FinalWidth, stats.FinalHeight)

				// Encode to JPEG
				var buf bytes.Buffer
				if err := jpeg.Encode(&buf, finalImg, &jpeg.Options{Quality: 90}); err != nil {
					fmt.Fprintf(os.Stderr, "Error encoding image: %v\n", err)
					os.Exit(1)
				}

				finalData := buf.Bytes()
				stats.FileSize = len(finalData)

				// Determine output filename
				outputFile := output
				fileExtension := "jpg"
				if mimeType != "" {
					exts, err := mime.ExtensionsByType(mimeType)
					if err == nil && len(exts) > 0 {
						fileExtension = exts[0][1:]
					}
				}
				_ = fileExtension // Keep for potential future use

				// Write file
				err = os.WriteFile(outputFile, finalData, 0644)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
					os.Exit(1)
				}

				stats.OutputFile = outputFile
			}
		}
	}

	stats.DurationMs = time.Since(startTime).Milliseconds()

	// Output stats as JSON
	jsonData, err := json.Marshal(stats)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(jsonData))
}
