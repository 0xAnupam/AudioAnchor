package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	appName       = "audio-anchor"
	legacyAppName = "sound-control"
	launchLabel   = "com.audio-anchor.daemon"
	pollInterval  = 2 * time.Second
)

type Settings struct {
	Output string `json:"output"`
	Input  string `json:"input"`
}

func findSwitchAudioSource() (string, error) {
	if path, err := exec.LookPath("SwitchAudioSource"); err == nil {
		return path, nil
	}
	for _, path := range []string{
		"/opt/homebrew/bin/SwitchAudioSource",
		"/usr/local/bin/SwitchAudioSource",
	} {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path, nil
		}
	}
	return "", errors.New("missing dependency. Install it with: brew install switchaudio-osx")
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

func switchAudioSource(args ...string) (string, error) {
	executable, err := findSwitchAudioSource()
	if err != nil {
		return "", err
	}
	cmd := exec.Command(executable, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		if errors.Is(cmd.Err, exec.ErrDot) {
			return "", err
		}
		return "", fmt.Errorf("SwitchAudioSource %v: %w: %s", args, err, output)
	}
	return string(output), nil
}

func currentDevice(deviceType string) (string, error) {
	output, err := switchAudioSource("-c", "-t", deviceType)
	if err != nil {
		return "", err
	}
	return trimLine(output), nil
}

func trimLine(value string) string {
	for len(value) > 0 && (value[len(value)-1] == '\n' || value[len(value)-1] == '\r') {
		value = value[:len(value)-1]
	}
	return value
}

func setDevice(deviceType, name string) error {
	_, err := switchAudioSource("-s", name, "-t", deviceType)
	return err
}

func deviceAvailable(deviceType, name string) (bool, error) {
	output, err := switchAudioSource("-a", "-t", deviceType)
	if err != nil {
		return false, err
	}
	for _, device := range strings.Split(output, "\n") {
		if trimLine(device) == name {
			return true, nil
		}
	}
	return false, nil
}

func installLaunchAgent() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	binaryDir := filepath.Join(home, ".local", "bin")
	binaryPath := filepath.Join(binaryDir, appName)
	if err := os.MkdirAll(binaryDir, 0755); err != nil {
		return err
	}
	currentExecutable, err := os.Executable()
	if err != nil {
		return err
	}
	binary, err := os.ReadFile(currentExecutable)
	if err != nil {
		return err
	}
	if err := os.WriteFile(binaryPath, binary, 0755); err != nil {
		return err
	}
	if output, err := exec.Command("codesign", "--force", "--sign", "-", binaryPath).CombinedOutput(); err != nil {
		return fmt.Errorf("could not sign installed binary: %w: %s", err, output)
	}

	launchDir := filepath.Join(home, "Library", "LaunchAgents")
	if err := os.MkdirAll(launchDir, 0755); err != nil {
		return err
	}
	logDir := filepath.Join(home, "Library", "Logs")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return err
	}
	plistPath := filepath.Join(launchDir, launchLabel+".plist")
	escapedBinary := html.EscapeString(binaryPath)
	escapedLogDir := html.EscapeString(logDir)
	escapedLogName := html.EscapeString(appName + ".log")
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>%s</string>
  <key>ProgramArguments</key>
  <array><string>%s</string><string>run</string></array>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>
  <key>StandardOutPath</key><string>%s/%s</string>
  <key>StandardErrorPath</key><string>%s/%s</string>
</dict>
</plist>
`, launchLabel, escapedBinary, escapedLogDir, escapedLogName, escapedLogDir, escapedLogName)
	if err := os.WriteFile(plistPath, []byte(plist), 0644); err != nil {
		return err
	}
	if err := removeLegacyLaunchAgents(home); err != nil {
		return err
	}
	domain := "gui/" + fmt.Sprint(os.Getuid())
	if _, err := exec.Command("launchctl", "bootout", domain, plistPath).CombinedOutput(); err != nil {
		// The service may not be loaded yet.
	}
	if output, err := exec.Command("launchctl", "bootstrap", domain, plistPath).CombinedOutput(); err != nil {
		return fmt.Errorf("could not start launch agent: %w: %s", err, output)
	}
	fmt.Printf("Installed and started %s\n", binaryPath)
	return nil
}

func removeLegacyLaunchAgents(home string) error {
	domain := "gui/" + fmt.Sprint(os.Getuid())
	for _, label := range []string{"com.sound-control.daemon", "com.anupam.sound-control"} {
		service := domain + "/" + label
		if _, err := exec.Command("launchctl", "print", service).CombinedOutput(); err == nil {
			if output, err := exec.Command("launchctl", "bootout", service).CombinedOutput(); err != nil {
				return fmt.Errorf("could not stop old launch agent %s: %w: %s", label, err, output)
			}
		}
		plistPath := filepath.Join(home, "Library", "LaunchAgents", label+".plist")
		if err := os.Remove(plistPath); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("could not remove old launch agent file %s: %w", plistPath, err)
		}
	}
	return nil
}

func uninstallLaunchAgent() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	plistPath := filepath.Join(home, "Library", "LaunchAgents", launchLabel+".plist")
	service := "gui/" + fmt.Sprint(os.Getuid()) + "/" + launchLabel
	if _, err := exec.Command("launchctl", "print", service).CombinedOutput(); err == nil {
		if output, err := exec.Command("launchctl", "bootout", service).CombinedOutput(); err != nil {
			return fmt.Errorf("could not stop launch agent: %w: %s", err, output)
		}
	}
	if err := os.Remove(plistPath); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := removeLegacyLaunchAgents(home); err != nil {
		return err
	}
	fmt.Println("Stopped and removed the launch agent.")
	return nil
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

func run(interval time.Duration) error {
	settings, err := loadRememberedSettings()
	if err != nil {
		return fmt.Errorf("load remembered settings (run '%s remember' first): %w", appName, err)
	}

	fmt.Printf("Watching sound devices; output=%q input=%q\n", settings.Output, settings.Input)
	for {
		output, err := currentDevice("output")
		if err == nil && output != "" && output != settings.Output {
			available, err := deviceAvailable("output", settings.Output)
			if err == nil && available {
				if err := setDevice("output", settings.Output); err != nil {
					fmt.Fprintf(os.Stderr, "Could not restore output: %v\n", err)
				} else {
					fmt.Printf("Restored output: %s\n", settings.Output)
				}
			}
		}

		input, err := currentDevice("input")
		if err == nil && input != "" && input != settings.Input {
			available, err := deviceAvailable("input", settings.Input)
			if err == nil && available {
				if err := setDevice("input", settings.Input); err != nil {
					fmt.Fprintf(os.Stderr, "Could not restore input: %v\n", err)
				} else {
					fmt.Printf("Restored input: %s\n", settings.Input)
				}
			}
		}
		time.Sleep(interval)
	}
}

func usage() {
	fmt.Printf("%s - remember and restore macOS sound devices\n", appName)
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Printf("  %s remember       Save current output and input\n", appName)
	fmt.Printf("  %s status         Show current devices\n", appName)
	fmt.Printf("  %s run [seconds]  Watch and restore remembered devices\n", appName)
	fmt.Printf("  %s install        Run automatically at login\n", appName)
	fmt.Printf("  %s uninstall      Remove automatic startup\n", appName)
	fmt.Println()
	fmt.Println("Requires: brew install switchaudio-osx")
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	if os.Args[1] == "help" || os.Args[1] == "-h" || os.Args[1] == "--help" {
		usage()
		return
	}
	var err error
	switch os.Args[1] {
	case "install":
		err = installLaunchAgent()
	case "uninstall":
		err = uninstallLaunchAgent()
	case "remember":
		if _, lookupErr := findSwitchAudioSource(); lookupErr != nil {
			err = lookupErr
			break
		}
		err = remember()
	case "status":
		if _, lookupErr := findSwitchAudioSource(); lookupErr != nil {
			err = lookupErr
			break
		}
		var output, input string
		output, err = currentDevice("output")
		if err == nil {
			input, err = currentDevice("input")
		}
		if err == nil {
			fmt.Printf("Output: %s\nInput: %s\n", output, input)
		}
	case "run":
		if _, lookupErr := findSwitchAudioSource(); lookupErr != nil {
			err = lookupErr
			break
		}
		interval := pollInterval
		if len(os.Args) == 3 {
			var seconds int
			if _, err = fmt.Sscanf(os.Args[2], "%d", &seconds); err == nil && seconds > 0 {
				interval = time.Duration(seconds) * time.Second
			}
		}
		err = run(interval)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", os.Args[1])
		usage()
		os.Exit(1)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
