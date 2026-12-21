package audioanchor

import (
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
)

const launchLabel = "com.audio-anchor.daemon"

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
