package audioanchor

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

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

func restorePreferredDevices(settings Settings) error {
	var restoreErrors []error
	for _, device := range []struct {
		deviceType string
		name       string
	}{
		{deviceType: "output", name: settings.Output},
		{deviceType: "input", name: settings.Input},
	} {
		if err := restoreDevice(device.deviceType, device.name); err != nil {
			restoreErrors = append(restoreErrors, fmt.Errorf("restore %s: %w", device.deviceType, err))
		}
	}
	return errors.Join(restoreErrors...)
}

func restoreDevice(deviceType, name string) error {
	current, err := currentDevice(deviceType)
	if err != nil {
		return err
	}
	if current == name {
		return nil
	}
	available, err := deviceAvailable(deviceType, name)
	if err != nil {
		return err
	}
	if !available {
		return nil
	}
	if err := setDevice(deviceType, name); err != nil {
		return err
	}
	fmt.Printf("Restored %s: %s\n", deviceType, name)
	return nil
}
