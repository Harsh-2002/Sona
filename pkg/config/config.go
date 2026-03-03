package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var configFilePath string

var ConfigCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage configuration settings",
	Long:  `Manage configuration settings for the sona tool.`,
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current configuration",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Current Configuration:")
		fmt.Printf("Default Model: %s\n", viper.GetString("last_session.speech_model"))
		fmt.Printf("Output Path: %s\n", GetOutputPath())
		fmt.Printf("Config File: %s\n", viper.ConfigFileUsed())
	},
}

func init() {
	ConfigCmd.AddCommand(configShowCmd)
}

// InitConfig initializes the configuration system
func InitConfig() {
	// Set default config file path
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Printf("Error getting home directory: %v\n", err)
		return
	}

	configDir := filepath.Join(home, ".sona")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		fmt.Printf("Error creating config directory: %v\n", err)
		return
	}

	configFilePath = filepath.Join(configDir, "config.toml")
	viper.SetConfigFile(configFilePath)
	viper.SetConfigType("toml")

	// Set defaults
	viper.SetDefault("output.default_path", filepath.Join(home, "sona"))
	viper.SetDefault("last_session.source_type", "")
	viper.SetDefault("last_session.speech_model", "small")
	viper.SetDefault("last_session.output_path", "")

	// Read config file (if exists)
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			fmt.Printf("Error reading config file: %v\n", err)
		}
	}

	// Write default config if it doesn't exist
	if _, err := os.Stat(configFilePath); os.IsNotExist(err) {
		if err := viper.WriteConfigAs(configFilePath); err != nil {
			fmt.Printf("Warning: Could not write default config file: %v\n", err)
		}
	}
}

// GetOutputPath returns the default output path
func GetOutputPath() string {
	return viper.GetString("output.default_path")
}

// GetLastSourceType returns the last used source type
func GetLastSourceType() string {
	return viper.GetString("last_session.source_type")
}

// GetLastSpeechModel returns the last used speech model
func GetLastSpeechModel() string {
	model := viper.GetString("last_session.speech_model")
	if model == "" {
		return "small"
	}
	return model
}

// GetLastOutputPath returns the last used output path
func GetLastOutputPath() string {
	return viper.GetString("last_session.output_path")
}

// SaveLastSession saves the last session settings
func SaveLastSession(sourceType, speechModel, outputPath string) error {
	viper.Set("last_session.source_type", sourceType)
	viper.Set("last_session.speech_model", speechModel)
	viper.Set("last_session.output_path", outputPath)

	// Persist config
	return viper.WriteConfig()
}
