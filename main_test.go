package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestTrimLine(t *testing.T) {
	if got := trimLine("AirPods\r\n"); got != "AirPods" {
		t.Fatalf("trimLine() = %q, want %q", got, "AirPods")
	}
}

func TestLoadSettingsRejectsEmptyDevices(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	data, err := json.Marshal(Settings{Output: "", Input: "MacBook Microphone"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := loadSettings(path); err == nil {
		t.Fatal("loadSettings() accepted empty output device")
	}
}

func TestLoadSettingsKeepsDeviceNames(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	want := Settings{Output: "My Bluetooth Headphones", Input: "Built-in Microphone"}
	data, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}

	got, err := loadSettings(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("loadSettings() = %+v, want %+v", got, want)
	}
}

func TestLoadSettingsWithFallbackUsesLegacySettings(t *testing.T) {
	legacyPath := filepath.Join(t.TempDir(), "legacy-settings.json")
	want := Settings{Output: "Bluetooth Headphones", Input: "Built-in Microphone"}
	data, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacyPath, data, 0600); err != nil {
		t.Fatal(err)
	}

	got, err := loadSettingsWithFallback(filepath.Join(t.TempDir(), "new-settings.json"), legacyPath)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("loadSettingsWithFallback() = %+v, want %+v", got, want)
	}
}
