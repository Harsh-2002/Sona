# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Sona is a CLI audio transcription tool written in Go. It converts audio files and YouTube videos into text using local transcription engines: whisper.cpp and NVIDIA Parakeet (via sherpa-onnx). Fully offline — no API keys or internet required for transcription. It manages its own external dependencies (yt-dlp, FFmpeg, whisper-cli, sherpa-onnx-offline) by downloading or building platform-specific binaries.

## Build & Development Commands

```bash
# Build for current platform (outputs to build/sona)
./scripts/build.sh

# Build for all platforms (linux/darwin/windows × amd64/arm64)
./scripts/build-all.sh

# Manual build
go build -ldflags="-s -w" -o build/sona cmd/sona/main.go

# Run directly
go run cmd/sona/main.go --help

# Tidy dependencies
go mod tidy

# Format and lint
gofmt -s -w .
goimports -w .
golangci-lint run
```

There are currently no Go tests in this project (`_test.go` files do not exist).

## Architecture

The entry point is `cmd/sona/main.go` which sets up a Cobra CLI with commands: `transcribe`, `config`, `interactive`, `install`, `status`, `model`.

### Package Structure (`pkg/`)

- **engine/** — Shared model registry and engine detection. Maps model names to engines (`"whisper"` or `"parakeet"`) via prefix routing. No dependencies on whisper/parakeet packages.
- **transcriber/** — Core transcription pipeline: validates audio files, converts to 16kHz mono WAV via FFmpeg, routes to whisper or parakeet engine for transcription, saves transcript. Handles FFmpeg binary download/installation per platform.
- **whisper/** — Manages whisper-cli binary (build from source on Linux/macOS, prebuilt on Windows). Downloads GGML models from Hugging Face to `~/.sona/models/`. Shells out to `whisper-cli` for transcription.
- **parakeet/** — Manages sherpa-onnx-offline binary (prebuilt downloads for all platforms). Downloads NVIDIA Parakeet model archives from sherpa-onnx GitHub releases to `~/.sona/models/`. Shells out to `sherpa-onnx-offline` for transcription.
- **youtube/** — Downloads audio from YouTube videos using yt-dlp. Manages yt-dlp binary download per platform with fallback logic.
- **config/** — TOML-based config stored at `~/.sona/config.toml` via Viper. Stores session preferences (model, output path).
- **interactive/** — Guided CLI mode with step-by-step prompts for transcription setup.
- **logger/** — File-based logging to `~/.sona/sona.log`.

### Data Flow

YouTube URL or local audio file → (yt-dlp download if YouTube) → FFmpeg 16kHz mono WAV conversion → engine routing (whisper-cli or sherpa-onnx-offline) → transcription → Save transcript to file.

## Key Dependencies

- **Go 1.23+** (toolchain 1.24.6)
- **cobra** — CLI framework
- **viper** — Configuration management
- External binaries managed at runtime: **yt-dlp**, **FFmpeg**, **whisper-cli**, **sherpa-onnx-offline**
- Whisper and Parakeet models stored in: `~/.sona/models/`

## Go Conventions

Follow the guidelines in `.github/agents/golang-agent.md`:
- Use `gofmt`, `goimports`, and `golangci-lint`
- Wrap errors with context using `fmt.Errorf` with `%w`
- Pass `context.Context` as first parameter
- Do not change API contracts without discussion
- Run `go mod tidy` after adding/removing dependencies

## CI/CD

GitHub Actions workflow (`.github/workflows/release.yml`) triggers on push to main/master, cross-compiles for 6 platform targets, and uploads binaries to a MinIO S3 bucket.

## Configuration

- Config file: `~/.sona/config.toml`
- Log file: `~/.sona/sona.log`
- Models directory: `~/.sona/models/`
- Dependencies installed to: `~/bin/`
