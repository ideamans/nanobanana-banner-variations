package main

import (
	"context"
	"fmt"
	"log"
	"mime"
	"os"

	"google.golang.org/genai"
)

var model = "gemini-3-pro-image-preview"

func loadFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", path, err)
	}
	return data, nil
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

	fmt.Printf("Generating banner: size=%s, output=%s\n", size, output)

	for result, err := range client.Models.GenerateContentStream(ctx, model, contents, config) {
		if err != nil {
			log.Fatal(err)
		}

		if len(result.Candidates) == 0 || result.Candidates[0].Content == nil || len(result.Candidates[0].Content.Parts) == 0 {
			continue
		}

		parts := result.Candidates[0].Content.Parts
		for _, part := range parts {
			if part.InlineData != nil {
				fileExtension := "jpg"
				if part.InlineData.MIMEType != "" {
					exts, err := mime.ExtensionsByType(part.InlineData.MIMEType)
					if err == nil && len(exts) > 0 {
						fileExtension = exts[0][1:]
					}
				}
				// Use output filename, but ensure correct extension
				outputFile := output
				if fileExtension != "" && !hasExtension(output, fileExtension) {
					outputFile = output
				}
				err := os.WriteFile(outputFile, part.InlineData.Data, 0644)
				if err != nil {
					fmt.Printf("Error writing file: %v\n", err)
					return
				}
				fmt.Printf("Saved file: %s\n", outputFile)
			} else if part.Text != "" {
				fmt.Print(part.Text)
			}
		}
	}
}

func hasExtension(filename, ext string) bool {
	if len(filename) < len(ext)+1 {
		return false
	}
	return filename[len(filename)-len(ext):] == ext
}
