package engine

import "strings"

// ModelInfo describes a transcription model.
type ModelInfo struct {
	Name      string
	Engine    string
	Size      string
	Speed     string // relative speed descriptor
	Accuracy  string // WER or accuracy descriptor
	Languages string // language support
	Params    string // parameter count
	Best      string // best use case
}

// allModels is the combined registry of all supported models.
var allModels = []ModelInfo{
	// Whisper models (whisper.cpp)
	{
		Name: "tiny", Engine: "whisper", Size: "~75MB",
		Speed: "Fastest", Accuracy: "~7.6% WER", Languages: "99 languages",
		Params: "39M", Best: "Quick drafts, real-time on weak hardware",
	},
	{
		Name: "base", Engine: "whisper", Size: "~142MB",
		Speed: "Fast", Accuracy: "~5.0% WER", Languages: "99 languages",
		Params: "74M", Best: "Light transcription, clear speech",
	},
	{
		Name: "small", Engine: "whisper", Size: "~466MB",
		Speed: "Balanced", Accuracy: "~3.4% WER", Languages: "99 languages",
		Params: "244M", Best: "General use, good speed/accuracy balance",
	},
	{
		Name: "medium", Engine: "whisper", Size: "~1.5GB",
		Speed: "Slower", Accuracy: "~2.9% WER", Languages: "99 languages",
		Params: "769M", Best: "Professional transcription",
	},
	{
		Name: "large", Engine: "whisper", Size: "~3GB",
		Speed: "Slowest", Accuracy: "~2.4% WER", Languages: "99 languages",
		Params: "1.5B", Best: "Maximum accuracy, all languages",
	},
	{
		Name: "turbo", Engine: "whisper", Size: "~1.6GB",
		Speed: "Fast", Accuracy: "~2.5% WER", Languages: "99 languages",
		Params: "809M", Best: "Best speed/accuracy ratio",
	},
	// Parakeet models (NVIDIA via sherpa-onnx)
	{
		Name: "parakeet-0.6b-v2", Engine: "parakeet", Size: "~630MB",
		Speed: "Fast", Accuracy: "~6.0% WER (HF avg)", Languages: "English",
		Params: "600M", Best: "Best English accuracy, punctuation",
	},
	{
		Name: "parakeet-0.6b-v3", Engine: "parakeet", Size: "~630MB",
		Speed: "Fast", Accuracy: "~6.3% WER (HF avg)", Languages: "25 European",
		Params: "600M", Best: "European languages, multilingual",
	},
}

// AllModels returns every registered model.
func AllModels() []ModelInfo {
	return allModels
}

// DetectEngine returns "whisper" or "parakeet" for a given model name.
func DetectEngine(modelName string) string {
	if strings.HasPrefix(modelName, "parakeet-") {
		return "parakeet"
	}
	return "whisper"
}

// IsValidModel checks whether the name matches any registered model.
func IsValidModel(modelName string) bool {
	for _, m := range allModels {
		if m.Name == modelName {
			return true
		}
	}
	return false
}

// ValidModelNames returns a flat list of all model names.
func ValidModelNames() []string {
	names := make([]string, len(allModels))
	for i, m := range allModels {
		names[i] = m.Name
	}
	return names
}

// ModelsByEngine returns models filtered by engine name.
func ModelsByEngine(engineName string) []ModelInfo {
	var out []ModelInfo
	for _, m := range allModels {
		if m.Engine == engineName {
			out = append(out, m)
		}
	}
	return out
}
