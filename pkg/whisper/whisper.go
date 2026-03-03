package whisper

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Harsh-2002/Sona/pkg/logger"
)

// Valid whisper model names
var validModels = []string{"tiny", "base", "small", "medium", "large", "turbo"}

// modelFileMap maps model names to their GGML filenames
var modelFileMap = map[string]string{
	"tiny":   "ggml-tiny.bin",
	"base":   "ggml-base.bin",
	"small":  "ggml-small.bin",
	"medium": "ggml-medium.bin",
	"large":  "ggml-large-v3.bin",
	"turbo":  "ggml-large-v3-turbo.bin",
}

// modelsDir returns the path to the models directory (~/.sona/models/)
func modelsDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(home, ".sona", "models"), nil
}

// FindWhisperBinary finds the whisper-cli binary in PATH or ~/bin/
func FindWhisperBinary() (string, error) {
	// Check PATH first
	if path, err := exec.LookPath("whisper-cli"); err == nil {
		return path, nil
	}

	// Check ~/bin/
	if runtime.GOOS != "windows" {
		home, err := os.UserHomeDir()
		if err == nil {
			binPath := filepath.Join(home, "bin", "whisper-cli")
			if _, err := os.Stat(binPath); err == nil {
				return binPath, nil
			}
		}
	} else {
		home, err := os.UserHomeDir()
		if err == nil {
			binPath := filepath.Join(home, "bin", "whisper-cli.exe")
			if _, err := os.Stat(binPath); err == nil {
				return binPath, nil
			}
		}
	}

	return "", fmt.Errorf("whisper-cli not found")
}

// InstallWhisper installs the whisper-cli binary.
// Linux/macOS: clones and builds from source.
// Windows: downloads a prebuilt binary from GitHub releases.
func InstallWhisper() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	binDir := filepath.Join(home, "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		return fmt.Errorf("failed to create bin directory: %w", err)
	}

	if runtime.GOOS == "windows" {
		return installWhisperWindows(binDir)
	}
	return installWhisperUnix(binDir)
}

// installWhisperUnix builds whisper.cpp from source on Linux/macOS
func installWhisperUnix(binDir string) error {
	logger.LogInfo("Building whisper.cpp from source")

	// Check for a C compiler
	if _, err := exec.LookPath("cc"); err != nil {
		if _, err := exec.LookPath("gcc"); err != nil {
			if _, err := exec.LookPath("clang"); err != nil {
				return fmt.Errorf("C compiler (cc/gcc/clang) is required to build whisper.cpp. Install one and retry")
			}
		}
	}

	// Check for git
	if _, err := exec.LookPath("git"); err != nil {
		return fmt.Errorf("git is required to build whisper.cpp. Install git and retry")
	}

	// Check for make
	if _, err := exec.LookPath("make"); err != nil {
		return fmt.Errorf("make is required to build whisper.cpp. Install make and retry")
	}

	// Clone into a temp directory
	tmpDir, err := os.MkdirTemp("", "whisper-build-*")
	if err != nil {
		return fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	fmt.Println("   Cloning whisper.cpp repository...")
	cmd := exec.Command("git", "clone", "--depth", "1", "https://github.com/ggml-org/whisper.cpp.git", tmpDir)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to clone whisper.cpp: %w", err)
	}

	fmt.Println("   Building whisper-cli (this may take a few minutes)...")
	cmd = exec.Command("make", "-j")
	cmd.Dir = tmpDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to build whisper.cpp: %w", err)
	}

	// Copy the built binary to ~/bin/
	srcBin := filepath.Join(tmpDir, "build", "bin", "whisper-cli")
	if _, err := os.Stat(srcBin); err != nil {
		// Fallback: older versions put it at the repo root
		srcBin = filepath.Join(tmpDir, "whisper-cli")
		if _, err := os.Stat(srcBin); err != nil {
			return fmt.Errorf("built binary not found at expected paths")
		}
	}

	dstBin := filepath.Join(binDir, "whisper-cli")
	src, err := os.Open(srcBin)
	if err != nil {
		return fmt.Errorf("failed to open built binary: %w", err)
	}
	defer src.Close()

	dst, err := os.OpenFile(dstBin, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return fmt.Errorf("failed to create destination binary: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return fmt.Errorf("failed to copy binary: %w", err)
	}

	logger.LogInfo("whisper-cli installed to %s", dstBin)
	return nil
}

// installWhisperWindows downloads a prebuilt whisper-cli binary for Windows
func installWhisperWindows(binDir string) error {
	logger.LogInfo("Downloading prebuilt whisper-cli for Windows")

	arch := runtime.GOARCH
	var assetName string
	switch arch {
	case "amd64":
		assetName = "whisper-bin-x64.zip"
	case "arm64":
		assetName = "whisper-bin-arm64.zip"
	default:
		return fmt.Errorf("unsupported Windows architecture: %s", arch)
	}

	// Use the latest release from whisper.cpp
	downloadURL := fmt.Sprintf("https://github.com/ggml-org/whisper.cpp/releases/latest/download/%s", assetName)
	logger.LogInfo("Downloading from: %s", downloadURL)

	zipPath := filepath.Join(binDir, assetName)
	fmt.Println("   Downloading whisper-cli for Windows...")

	cmd := exec.Command("curl", "-L", "-o", zipPath, downloadURL)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to download whisper-cli: %w (%s)", err, string(output))
	}

	// Extract the zip
	cmd = exec.Command("tar", "-xf", zipPath, "-C", binDir)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to extract whisper-cli: %w (%s)", err, string(output))
	}

	os.Remove(zipPath)

	// Verify the binary exists
	exePath := filepath.Join(binDir, "whisper-cli.exe")
	if _, err := os.Stat(exePath); err != nil {
		return fmt.Errorf("whisper-cli.exe not found after extraction")
	}

	logger.LogInfo("whisper-cli installed to %s", exePath)
	return nil
}

// DownloadModel downloads a GGML model from Hugging Face
func DownloadModel(name string) error {
	if !IsValidModel(name) {
		return fmt.Errorf("invalid model name %q; valid models: %s", name, strings.Join(validModels, ", "))
	}

	dir, err := modelsDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create models directory: %w", err)
	}

	filename := modelFileMap[name]
	destPath := filepath.Join(dir, filename)

	// Check if already downloaded
	if _, err := os.Stat(destPath); err == nil {
		fmt.Printf("   Model %q already downloaded at %s\n", name, destPath)
		return nil
	}

	downloadURL := fmt.Sprintf("https://huggingface.co/ggerganov/whisper.cpp/resolve/main/%s", filename)
	logger.LogInfo("Downloading model %s from %s", name, downloadURL)

	fmt.Printf("   Downloading model %q (%s)...\n", name, filename)

	// Use curl for download with progress
	cmd := exec.Command("curl", "-L", "--progress-bar", "-o", destPath, downloadURL)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		os.Remove(destPath) // clean up partial download
		return fmt.Errorf("failed to download model %q: %w", name, err)
	}

	// Verify file was downloaded
	info, err := os.Stat(destPath)
	if err != nil || info.Size() == 0 {
		os.Remove(destPath)
		return fmt.Errorf("downloaded model file is empty or missing")
	}

	logger.LogInfo("Model %s downloaded to %s (%d bytes)", name, destPath, info.Size())
	fmt.Printf("   Model %q downloaded successfully\n", name)
	return nil
}

// IsModelDownloaded checks if a model is already downloaded
func IsModelDownloaded(name string) bool {
	dir, err := modelsDir()
	if err != nil {
		return false
	}
	filename, ok := modelFileMap[name]
	if !ok {
		return false
	}
	info, err := os.Stat(filepath.Join(dir, filename))
	return err == nil && info.Size() > 0
}

// ListDownloadedModels returns a list of downloaded model names
func ListDownloadedModels() []string {
	dir, err := modelsDir()
	if err != nil {
		return nil
	}

	var models []string
	for name, filename := range modelFileMap {
		path := filepath.Join(dir, filename)
		if info, err := os.Stat(path); err == nil && info.Size() > 0 {
			models = append(models, name)
		}
	}
	return models
}

// DeleteModel removes a downloaded model
func DeleteModel(name string) error {
	if !IsValidModel(name) {
		return fmt.Errorf("invalid model name %q; valid models: %s", name, strings.Join(validModels, ", "))
	}

	dir, err := modelsDir()
	if err != nil {
		return err
	}

	filename := modelFileMap[name]
	path := filepath.Join(dir, filename)

	if _, err := os.Stat(path); os.IsNotExist(err) {
		return fmt.Errorf("model %q is not downloaded", name)
	}

	if err := os.Remove(path); err != nil {
		return fmt.Errorf("failed to delete model %q: %w", name, err)
	}

	logger.LogInfo("Model %s deleted", name)
	return nil
}

// IsValidModel checks whether the given name is a supported whisper model
func IsValidModel(name string) bool {
	for _, m := range validModels {
		if m == name {
			return true
		}
	}
	return false
}

// ValidModels returns the list of valid model names
func ValidModels() []string {
	return validModels
}

// Transcribe runs whisper-cli on the given audio file and returns the transcript text
func Transcribe(audioPath, modelName string) (string, error) {
	whisperBin, err := FindWhisperBinary()
	if err != nil {
		return "", fmt.Errorf("whisper-cli not found: %w", err)
	}

	if !IsValidModel(modelName) {
		return "", fmt.Errorf("invalid model %q; valid models: %s", modelName, strings.Join(validModels, ", "))
	}

	if !IsModelDownloaded(modelName) {
		return "", fmt.Errorf("model %q is not downloaded; run 'sona model download %s' first", modelName, modelName)
	}

	dir, err := modelsDir()
	if err != nil {
		return "", err
	}
	modelPath := filepath.Join(dir, modelFileMap[modelName])

	// Determine thread count (use half of available CPUs, minimum 1)
	threads := runtime.NumCPU() / 2
	if threads < 1 {
		threads = 1
	}

	// Create a temp prefix for whisper output files
	tmpDir, err := os.MkdirTemp("", "sona-whisper-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	outPrefix := filepath.Join(tmpDir, "transcript")

	logger.LogInfo("Running whisper-cli: model=%s, audio=%s, threads=%d", modelName, audioPath, threads)

	cmd := exec.Command(whisperBin,
		"-m", modelPath,
		"-f", audioPath,
		"-l", "auto",
		"-t", fmt.Sprintf("%d", threads),
		"--no-prints",
		"-otxt",
		"-of", outPrefix,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("whisper-cli failed: %w", err)
	}

	// Read the output text file
	txtPath := outPrefix + ".txt"
	data, err := os.ReadFile(txtPath)
	if err != nil {
		return "", fmt.Errorf("failed to read whisper output: %w", err)
	}

	text := strings.TrimSpace(string(data))
	if text == "" {
		return "", fmt.Errorf("whisper produced empty transcript")
	}

	logger.LogInfo("Transcription complete: %d characters", len(text))
	return text, nil
}

// ModelFilePath returns the full path to a model file
func ModelFilePath(name string) string {
	dir, err := modelsDir()
	if err != nil {
		return ""
	}
	filename, ok := modelFileMap[name]
	if !ok {
		return ""
	}
	return filepath.Join(dir, filename)
}

// httpDownload downloads a URL to a local file path (used internally)
func httpDownload(url, destPath string) error {
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("HTTP GET failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	out, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer out.Close()

	if _, err := io.Copy(out, resp.Body); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}
