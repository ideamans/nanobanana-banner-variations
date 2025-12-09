# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

A Go CLI tool that generates banner ad variations using Google's Gemini AI (gemini-3-pro-image-preview model). Given a spec file, background image, and creative example, it generates banner images at specified sizes and performs resize/crop to exact dimensions.

## Development Commands

```bash
# Build the CLI tool
go build -o banner-gen .

# Run banner generation for a single size
./banner-gen banner <size> <output-file>
# Example: ./banner-gen banner 160x600 generated/banner-160x600.jpg

# Generate all standard banner sizes (builds automatically if needed)
./banner.sh
```

## Architecture

**Single-file CLI (`main.go`):**
- Uses Gemini AI API (`google.golang.org/genai`) for image generation
- Loads campaign spec from `spec.yml` (YAML with brand info, copy, pricing, design guidelines)
- Uses `banner-background.jpg` and `creative-example.jpg` as reference images
- Performs resize and center-crop to exact target dimensions using Lanczos3 algorithm
- Outputs stats as JSON to stdout (tokens used, dimensions, timing)

**Key Dependencies:**
- `google.golang.org/genai` - Gemini AI client
- `github.com/nfnt/resize` - Image resizing

**Environment:**
- Requires `GOOGLE_API_KEY` or equivalent Gemini API credentials
- Go 1.24+

**Standard Banner Sizes (from `banner.sh`):**
- 160x600, 300x250, 728x90, 320x50, 300x600, 1200x628
