package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Harsh-2002/Sona/pkg/config"
	"github.com/Harsh-2002/Sona/pkg/engine"
	"github.com/Harsh-2002/Sona/pkg/interactive"
	"github.com/Harsh-2002/Sona/pkg/logger"
	"github.com/Harsh-2002/Sona/pkg/parakeet"
	"github.com/Harsh-2002/Sona/pkg/transcriber"
	"github.com/Harsh-2002/Sona/pkg/whisper"
	"github.com/Harsh-2002/Sona/pkg/youtube"
	"github.com/spf13/cobra"
)

// Version will be set by the build process
var version = "dev"

var rootCmd = &cobra.Command{
	Use:   "sona",
	Short: "Audio Transcription Tool",
	Long: `Sona - Audio Transcription Tool

Fully offline transcription powered by whisper.cpp and NVIDIA Parakeet (via sherpa-onnx).
No API keys required.

Features:
- Transcribe local audio files
- Download and transcribe YouTube videos
- Multiple engines: Whisper and Parakeet models
- Save transcripts to custom or default paths
- Interactive mode for guided experience`,
	Run: func(cmd *cobra.Command, args []string) {
		interactive.InteractiveCmd.Run(cmd, args)
	},
}

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install dependencies for the current platform",
	Long:  "Install yt-dlp, FFmpeg, whisper-cli, and sherpa-onnx dependencies for the current platform, and download the default whisper model.",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Sona Dependency Installation")
		fmt.Println("============================")

		// Install yt-dlp
		fmt.Println("\n1. YouTube Download (yt-dlp):")
		fmt.Println("   Installing...")
		if err := youtube.InstallYtDlp(); err != nil {
			fmt.Printf("   Failed: %v\n", err)
			fmt.Println("   Check logs at:", logger.GetLogPath())
			os.Exit(1)
		}
		fmt.Println("   Installed successfully")

		// Install FFmpeg
		fmt.Println("\n2. Audio Processing (FFmpeg):")
		fmt.Println("   Installing...")
		if err := transcriber.InstallFFmpeg(); err != nil {
			fmt.Printf("   Failed: %v\n", err)
			fmt.Println("   Check logs at:", logger.GetLogPath())
			os.Exit(1)
		}
		fmt.Println("   Installed successfully")

		// On macOS, also check for ffprobe
		if runtime.GOOS == "darwin" {
			fmt.Println("\n3. macOS Audio Tools (ffprobe):")
			if _, err := transcriber.FindBinary("ffprobe"); err != nil {
				fmt.Println("   ffprobe not found after FFmpeg installation")
				fmt.Println("   This might cause issues with YouTube downloads")
			} else {
				fmt.Println("   Available")
			}
		}

		// Install whisper-cli
		fmt.Println("\n4. Transcription Engine (whisper-cli):")
		if _, err := whisper.FindWhisperBinary(); err == nil {
			fmt.Println("   Already installed")
		} else {
			fmt.Println("   Installing (this may take a few minutes)...")
			if err := whisper.InstallWhisper(); err != nil {
				fmt.Printf("   Failed: %v\n", err)
				fmt.Println("   Check logs at:", logger.GetLogPath())
				os.Exit(1)
			}
			fmt.Println("   Installed successfully")
		}

		// Install sherpa-onnx (optional — non-fatal if it fails)
		fmt.Println("\n5. Transcription Engine (sherpa-onnx-offline):")
		if _, err := parakeet.FindSherpaOnnxBinary(); err == nil {
			fmt.Println("   Already installed")
		} else {
			fmt.Println("   Installing...")
			if err := parakeet.InstallSherpaOnnx(); err != nil {
				fmt.Printf("   Failed (optional): %v\n", err)
				fmt.Println("   Parakeet models won't be available. You can retry later with 'sona install'.")
			} else {
				fmt.Println("   Installed successfully")
			}
		}

		// Download default model
		fmt.Println("\n6. Default Whisper Model (small):")
		if whisper.IsModelDownloaded("small") {
			fmt.Println("   Already downloaded")
		} else {
			fmt.Println("   Downloading default model (small, ~466MB)...")
			if err := whisper.DownloadModel("small"); err != nil {
				fmt.Printf("   Failed: %v\n", err)
				fmt.Println("   You can download it later with: sona model download small")
			} else {
				fmt.Println("   Downloaded successfully")
			}
		}

		fmt.Println("\nInstallation completed!")
		fmt.Println("Run 'sona status' to verify the installation")
	},
}

var modelCmd = &cobra.Command{
	Use:   "model",
	Short: "Manage transcription models",
	Long:  "Download, list, and remove transcription models (Whisper and Parakeet).",
}

var modelDownloadCmd = &cobra.Command{
	Use:   "download [name]",
	Short: "Download a transcription model",
	Long:  fmt.Sprintf("Download a transcription model. Available models: %s", strings.Join(engine.ValidModelNames(), ", ")),
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		if !engine.IsValidModel(name) {
			fmt.Printf("Invalid model name %q. Available models: %s\n", name, strings.Join(engine.ValidModelNames(), ", "))
			os.Exit(1)
		}

		if engine.DetectEngine(name) == "parakeet" {
			fmt.Printf("Downloading parakeet model %q...\n", name)
			if err := parakeet.DownloadModel(name); err != nil {
				fmt.Printf("Error: %v\n", err)
				os.Exit(1)
			}
		} else {
			fmt.Printf("Downloading whisper model %q...\n", name)
			if err := whisper.DownloadModel(name); err != nil {
				fmt.Printf("Error: %v\n", err)
				os.Exit(1)
			}
		}
		fmt.Printf("Model %q is ready to use.\n", name)
	},
}

var modelListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available transcription models",
	Run: func(cmd *cobra.Command, args []string) {
		// Build download status sets
		whisperDownloaded := make(map[string]bool)
		for _, m := range whisper.ListDownloadedModels() {
			whisperDownloaded[m] = true
		}
		parakeetDownloaded := make(map[string]bool)
		for _, m := range parakeet.ListDownloadedModels() {
			parakeetDownloaded[m] = true
		}

		printModelSection := func(title string, models []engine.ModelInfo, downloaded map[string]bool) {
			fmt.Println(title)
			fmt.Println(strings.Repeat("=", len(title)))
			for _, m := range models {
				mark := " "
				if downloaded[m.Name] {
					mark = "*"
				}
				fmt.Printf("  [%s] %-18s  %s | %s | %s | %s\n",
					mark, m.Name, m.Size, m.Speed, m.Accuracy, m.Languages)
				fmt.Printf("      %s (%s params) — %s\n", m.Engine, m.Params, m.Best)
			}
		}

		printModelSection(
			"Whisper Models (whisper.cpp — 99 languages)",
			engine.ModelsByEngine("whisper"), whisperDownloaded,
		)
		fmt.Println()
		printModelSection(
			"Parakeet Models (NVIDIA, via sherpa-onnx — faster, high accuracy)",
			engine.ModelsByEngine("parakeet"), parakeetDownloaded,
		)

		fmt.Println("\n  [*] = downloaded")

		totalDownloaded := len(whisperDownloaded) + len(parakeetDownloaded)
		if totalDownloaded == 0 {
			fmt.Println("\nNo models downloaded. Run 'sona model download <name>' to get started.")
			fmt.Println("Recommended: sona model download small")
		}
	},
}

var modelRemoveCmd = &cobra.Command{
	Use:   "remove [name]",
	Short: "Remove a downloaded model",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		var err error
		if engine.DetectEngine(name) == "parakeet" {
			err = parakeet.DeleteModel(name)
		} else {
			err = whisper.DeleteModel(name)
		}
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Model %q removed.\n", name)
	},
}

func init() {
	// Initialize configuration
	config.InitConfig()

	// Add commands
	rootCmd.AddCommand(transcriber.TranscribeCmd)
	rootCmd.AddCommand(config.ConfigCmd)
	rootCmd.AddCommand(interactive.InteractiveCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(installCmd)
	rootCmd.AddCommand(modelCmd)

	// Model subcommands
	modelCmd.AddCommand(modelDownloadCmd)
	modelCmd.AddCommand(modelListCmd)
	modelCmd.AddCommand(modelRemoveCmd)
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check system status and dependencies",
	Long:  "Check the status of yt-dlp, FFmpeg, whisper-cli dependencies and downloaded models",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Sona System Status")
		fmt.Println("==================")

		// Check yt-dlp
		fmt.Println("\n1. YouTube Download (yt-dlp):")
		if ytdlpPath, err := youtube.FindBinary("yt-dlp"); err == nil {
			fmt.Printf("   Available at: %s\n", ytdlpPath)
		} else {
			fmt.Println("   Not found (run 'sona install' to install)")
		}

		// Check FFmpeg
		fmt.Println("\n2. Audio Processing (FFmpeg):")
		if ffmpegPath, err := transcriber.FindBinary("ffmpeg"); err == nil {
			fmt.Printf("   FFmpeg available at: %s\n", ffmpegPath)

			// On macOS, also check for ffprobe
			if runtime.GOOS == "darwin" {
				if ffprobePath, err := transcriber.FindBinary("ffprobe"); err == nil {
					fmt.Printf("   ffprobe available at: %s\n", ffprobePath)
				} else {
					fmt.Println("   ffprobe not found (run 'sona install' to install)")
				}
			}
		} else {
			fmt.Println("   Not found (run 'sona install' to install)")
		}

		// Check whisper-cli
		fmt.Println("\n3. Transcription Engine (whisper-cli):")
		if whisperPath, err := whisper.FindWhisperBinary(); err == nil {
			fmt.Printf("   Available at: %s\n", whisperPath)
		} else {
			fmt.Println("   Not found (run 'sona install' to install)")
		}

		// Check sherpa-onnx-offline
		fmt.Println("\n4. Transcription Engine (sherpa-onnx-offline):")
		if sherpaPath, err := parakeet.FindSherpaOnnxBinary(); err == nil {
			fmt.Printf("   Available at: %s\n", sherpaPath)
		} else {
			fmt.Println("   Not found (run 'sona install' to install)")
		}

		// Check downloaded models
		fmt.Println("\n5. Downloaded Models:")
		whisperModels := whisper.ListDownloadedModels()
		parakeetModels := parakeet.ListDownloadedModels()
		if len(whisperModels) > 0 || len(parakeetModels) > 0 {
			for _, m := range whisperModels {
				fmt.Printf("   - %s (whisper)\n", m)
			}
			for _, m := range parakeetModels {
				fmt.Printf("   - %s (parakeet)\n", m)
			}
		} else {
			fmt.Println("   None (run 'sona model download small' to get started)")
		}

		// Check output directory
		fmt.Println("\n6. Default Output Directory:")
		defaultPath := config.GetOutputPath()
		fmt.Printf("   %s\n", defaultPath)

		// Check if directory exists and is writable
		if info, err := os.Stat(defaultPath); err == nil && info.IsDir() {
			if testFile := os.WriteFile(filepath.Join(defaultPath, ".test"), []byte("test"), 0644); testFile == nil {
				os.Remove(filepath.Join(defaultPath, ".test"))
				fmt.Println("   Directory exists and is writable")
			} else {
				fmt.Println("   Directory exists but may not be writable")
			}
		} else {
			fmt.Println("   Directory does not exist (will be created automatically)")
		}

		fmt.Println("\nStatus check completed!")
	},
}

func main() {
	// Initialize logger
	if err := logger.InitLogger(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.CloseLogger()

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
