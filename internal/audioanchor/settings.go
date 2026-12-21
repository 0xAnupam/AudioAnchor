package audioanchor

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Settings struct {
	Output string `json:"output"`
	Input  string `json:"input"`
}

func configPath() (string, error) {
	return settingsPath(appName)
}

func legacyConfigPath() (string, error) {
	return settingsPath(legacyAppName)
}

func settingsPath(name string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name, "settings.json"), nil
}

func loadSettings(path string) (Settings, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Settings{}, err
	}
	var settings Settings
	if err := json.Unmarshal(data, &settings); err != nil {
		return Settings{}, err
	}
	if strings.TrimSpace(settings.Output) == "" || strings.TrimSpace(settings.Input) == "" {
		return Settings{}, errors.New("settings file contains an empty output or input device")
	}
	return settings, nil
}

func saveSettings(settings Settings) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0600)
}

func loadRememberedSettings() (Settings, error) {
	path, err := configPath()
	if err != nil {
		return Settings{}, err
	}
	legacyPath, err := legacyConfigPath()
	if err != nil {
		return Settings{}, err
	}
	return loadSettingsWithFallback(path, legacyPath)
}

func loadSettingsWithFallback(path, legacyPath string) (Settings, error) {
	settings, err := loadSettings(path)
	if err == nil || !os.IsNotExist(err) {
		return settings, err
	}
	return loadSettings(legacyPath)
}

func remember() error {
	output, err := currentDevice("output")
	if err != nil {
		return err
	}
	input, err := currentDevice("input")
	if err != nil {
		return err
	}
	if err := saveSettings(Settings{Output: output, Input: input}); err != nil {
		return err
	}
	path, _ := configPath()
	fmt.Printf("Remembered output=%q input=%q\nSaved to %s\n", output, input, path)
	return nil
}
