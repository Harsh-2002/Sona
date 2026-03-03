package parakeet

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Harsh-2002/Sona/pkg/logger"
)

// sherpaOnnxVersion is the sherpa-onnx release used for binary downloads.
const sherpaOnnxVersion = "v1.12.28"

// parakeetModel describes one parakeet model archive.
type parakeetModel struct {
	DirName string // directory name after extraction (also archive base name)
	Archive string // .tar.bz2 filename
}

// modelRegistry maps user-facing model names to archive metadata.
var modelRegistry = map[string]parakeetModel{
	"parakeet-0.6b-v2": {
		DirName: "sherpa-onnx-nemo-parakeet-tdt-0.6b-v2-int8",
		Archive: "sherpa-onnx-nemo-parakeet-tdt-0.6b-v2-int8.tar.bz2",
	},
	"parakeet-0.6b-v3": {
		DirName: "sherpa-onnx-nemo-parakeet-tdt-0.6b-v3-int8",
		Archive: "sherpa-onnx-nemo-parakeet-tdt-0.6b-v3-int8.tar.bz2",
	},
}

// validModels is the ordered list of parakeet model names.
var validModels = []string{"parakeet-0.6b-v2", "parakeet-0.6b-v3"}

// modelsDir returns ~/.sona/models/
func modelsDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(home, ".sona", "models"), nil
}

// FindSherpaOnnxBinary locates sherpa-onnx-offline in PATH or ~/bin/.
func FindSherpaOnnxBinary() (string, error) {
	binaryName := "sherpa-onnx-offline"
	if runtime.GOOS == "windows" {
		binaryName = "sherpa-onnx-offline.exe"
	}

	// Check PATH
	if path, err := exec.LookPath(binaryName); err == nil {
		return path, nil
	}

	// Check ~/bin/
	home, err := os.UserHomeDir()
	if err == nil {
		binPath := filepath.Join(home, "bin", binaryName)
		if _, err := os.Stat(binPath); err == nil {
			return binPath, nil
		}
	}

	return "", fmt.Errorf("sherpa-onnx-offline not found")
}

// InstallSherpaOnnx downloads and installs the sherpa-onnx-offline binary.
func InstallSherpaOnnx() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	binDir := filepath.Join(home, "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		return fmt.Errorf("failed to create bin directory: %w", err)
	}

	archiveName, extractedDir := sherpaOnnxArchiveInfo()
	if archiveName == "" {
		return fmt.Errorf("unsupported platform: %s/%s", runtime.GOOS, runtime.GOARCH)
	}

	downloadURL := fmt.Sprintf(
		"https://github.com/k2-fsa/sherpa-onnx/releases/download/%s/%s",
		sherpaOnnxVersion, archiveName,
	)
	logger.LogInfo("Downloading sherpa-onnx from: %s", downloadURL)

	// Download to temp directory
	tmpDir, err := os.MkdirTemp("", "sherpa-onnx-install-*")
	if err != nil {
		return fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	archivePath := filepath.Join(tmpDir, archiveName)
	fmt.Println("   Downloading sherpa-onnx-offline...")
	cmd := exec.Command("curl", "-L", "--progress-bar", "-o", archivePath, downloadURL)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to download sherpa-onnx: %w", err)
	}

	// Extract the archive
	fmt.Println("   Extracting...")
	cmd = exec.Command("tar", "-xjf", archivePath, "-C", tmpDir)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to extract sherpa-onnx: %w (%s)", err, string(output))
	}

	// Copy the binary to ~/bin/
	binaryName := "sherpa-onnx-offline"
	if runtime.GOOS == "windows" {
		binaryName = "sherpa-onnx-offline.exe"
	}

	srcBin := filepath.Join(tmpDir, extractedDir, "bin", binaryName)
	if _, err := os.Stat(srcBin); err != nil {
		return fmt.Errorf("sherpa-onnx-offline binary not found in extracted archive: %w", err)
	}

	dstBin := filepath.Join(binDir, binaryName)
	data, err := os.ReadFile(srcBin)
	if err != nil {
		return fmt.Errorf("failed to read extracted binary: %w", err)
	}
	if err := os.WriteFile(dstBin, data, 0755); err != nil {
		return fmt.Errorf("failed to write binary to %s: %w", dstBin, err)
	}

	logger.LogInfo("sherpa-onnx-offline installed to %s", dstBin)
	return nil
}

// sherpaOnnxArchiveInfo returns (archiveName, extractedDirName) for the current platform.
func sherpaOnnxArchiveInfo() (string, string) {
	var platformSuffix string

	switch runtime.GOOS {
	case "linux":
		switch runtime.GOARCH {
		case "amd64":
			platformSuffix = "linux-x64-static"
		case "arm64":
			platformSuffix = "linux-aarch64-static"
		}
	case "darwin":
		platformSuffix = "osx-universal2-static"
	case "windows":
		switch runtime.GOARCH {
		case "amd64":
			platformSuffix = "win-x64-static-MT-Release"
		case "arm64":
			platformSuffix = "win-arm64-static-MT-Release"
		}
	}

	if platformSuffix == "" {
		return "", ""
	}

	dirName := fmt.Sprintf("sherpa-onnx-%s-%s", sherpaOnnxVersion, platformSuffix)
	archiveName := dirName + ".tar.bz2"
	return archiveName, dirName
}

// DownloadModel downloads a parakeet model archive and extracts it.
func DownloadModel(name string) error {
	model, ok := modelRegistry[name]
	if !ok {
		return fmt.Errorf("invalid parakeet model %q; valid models: %s", name, strings.Join(validModels, ", "))
	}

	dir, err := modelsDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create models directory: %w", err)
	}

	modelDir := filepath.Join(dir, model.DirName)

	// Check if already downloaded
	if IsModelDownloaded(name) {
		fmt.Printf("   Model %q already downloaded at %s\n", name, modelDir)
		return nil
	}

	downloadURL := fmt.Sprintf(
		"https://github.com/k2-fsa/sherpa-onnx/releases/download/asr-models/%s",
		model.Archive,
	)
	logger.LogInfo("Downloading parakeet model %s from %s", name, downloadURL)

	fmt.Printf("   Downloading model %q (%s)...\n", name, model.Archive)

	// Download to models directory
	archivePath := filepath.Join(dir, model.Archive)
	cmd := exec.Command("curl", "-L", "--progress-bar", "-o", archivePath, downloadURL)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		os.Remove(archivePath)
		return fmt.Errorf("failed to download model %q: %w", name, err)
	}

	// Extract
	fmt.Println("   Extracting model files...")
	cmd = exec.Command("tar", "-xjf", archivePath, "-C", dir)
	if output, err := cmd.CombinedOutput(); err != nil {
		os.Remove(archivePath)
		return fmt.Errorf("failed to extract model: %w (%s)", err, string(output))
	}

	// Clean up the archive
	os.Remove(archivePath)

	// Verify the model directory was created with the sentinel file
	tokensPath := filepath.Join(modelDir, "tokens.txt")
	if _, err := os.Stat(tokensPath); err != nil {
		os.RemoveAll(modelDir)
		return fmt.Errorf("model extraction succeeded but tokens.txt not found in %s", modelDir)
	}

	logger.LogInfo("Model %s downloaded to %s", name, modelDir)
	fmt.Printf("   Model %q downloaded successfully\n", name)
	return nil
}

// IsModelDownloaded checks if the model directory exists with the tokens.txt sentinel.
func IsModelDownloaded(name string) bool {
	model, ok := modelRegistry[name]
	if !ok {
		return false
	}
	dir, err := modelsDir()
	if err != nil {
		return false
	}
	tokensPath := filepath.Join(dir, model.DirName, "tokens.txt")
	_, err = os.Stat(tokensPath)
	return err == nil
}

// ListDownloadedModels returns parakeet model names that are downloaded.
func ListDownloadedModels() []string {
	var models []string
	for _, name := range validModels {
		if IsModelDownloaded(name) {
			models = append(models, name)
		}
	}
	return models
}

// DeleteModel removes a downloaded parakeet model directory.
func DeleteModel(name string) error {
	model, ok := modelRegistry[name]
	if !ok {
		return fmt.Errorf("invalid parakeet model %q; valid models: %s", name, strings.Join(validModels, ", "))
	}

	dir, err := modelsDir()
	if err != nil {
		return err
	}

	modelDir := filepath.Join(dir, model.DirName)
	if _, err := os.Stat(modelDir); os.IsNotExist(err) {
		return fmt.Errorf("model %q is not downloaded", name)
	}

	if err := os.RemoveAll(modelDir); err != nil {
		return fmt.Errorf("failed to delete model %q: %w", name, err)
	}

	logger.LogInfo("Model %s deleted", name)
	return nil
}

// IsValidModel checks whether the name is a supported parakeet model.
func IsValidModel(name string) bool {
	_, ok := modelRegistry[name]
	return ok
}

// ValidModels returns the list of valid parakeet model names.
func ValidModels() []string {
	return validModels
}

// Transcribe runs sherpa-onnx-offline on the given WAV file and returns the transcript.
func Transcribe(audioPath, modelName string) (string, error) {
	sherpaPath, err := FindSherpaOnnxBinary()
	if err != nil {
		return "", fmt.Errorf("sherpa-onnx-offline not found: %w", err)
	}

	if !IsValidModel(modelName) {
		return "", fmt.Errorf("invalid parakeet model %q; valid models: %s", modelName, strings.Join(validModels, ", "))
	}

	if !IsModelDownloaded(modelName) {
		return "", fmt.Errorf("model %q is not downloaded; run 'sona model download %s' first", modelName, modelName)
	}

	dir, err := modelsDir()
	if err != nil {
		return "", err
	}

	model := modelRegistry[modelName]
	modelDir := filepath.Join(dir, model.DirName)

	// Determine thread count (use half of available CPUs, minimum 1)
	threads := runtime.NumCPU() / 2
	if threads < 1 {
		threads = 1
	}

	encoderPath := filepath.Join(modelDir, "encoder.int8.onnx")
	decoderPath := filepath.Join(modelDir, "decoder.int8.onnx")
	joinerPath := filepath.Join(modelDir, "joiner.int8.onnx")
	tokensPath := filepath.Join(modelDir, "tokens.txt")

	logger.LogInfo("Running sherpa-onnx-offline: model=%s, audio=%s, threads=%d", modelName, audioPath, threads)

	cmd := exec.Command(sherpaPath,
		fmt.Sprintf("--tokens=%s", tokensPath),
		fmt.Sprintf("--encoder=%s", encoderPath),
		fmt.Sprintf("--decoder=%s", decoderPath),
		fmt.Sprintf("--joiner=%s", joinerPath),
		fmt.Sprintf("--num-threads=%d", threads),
		audioPath,
	)

	// sherpa-onnx-offline writes all output (including JSON results) to stderr.
	var combined bytes.Buffer
	cmd.Stdout = &combined
	cmd.Stderr = &combined

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("sherpa-onnx-offline failed: %w\noutput: %s", err, combined.String())
	}

	// Extract the text from the JSON line in the output.
	text := extractTextFromOutput(combined.String())
	if text == "" {
		return "", fmt.Errorf("sherpa-onnx-offline produced empty transcript")
	}

	logger.LogInfo("Transcription complete: %d characters", len(text))
	return text, nil
}

// extractTextFromOutput parses sherpa-onnx-offline stdout, which contains
// the filename, a JSON line with {"text": "..."}, a separator line, and stats.
func extractTextFromOutput(output string) string {
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "{") {
			continue
		}
		var result struct {
			Text string `json:"text"`
		}
		if err := json.Unmarshal([]byte(line), &result); err == nil && result.Text != "" {
			return strings.TrimSpace(result.Text)
		}
	}
	return ""
}
