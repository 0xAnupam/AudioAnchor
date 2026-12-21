package audioanchor

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

const (
	appName       = "audio-anchor"
	legacyAppName = "sound-control"
)

// Run executes an AudioAnchor command.
func Run(args []string) error {
	if len(args) == 0 {
		return errors.New(usage())
	}

	switch args[0] {
	case "help", "-h", "--help":
		fmt.Println(usage())
		return nil
	case "install":
		return installLaunchAgent()
	case "uninstall":
		return uninstallLaunchAgent()
	case "remember":
		if err := requireSwitchAudioSource(); err != nil {
			return err
		}
		return remember()
	case "status":
		if err := requireSwitchAudioSource(); err != nil {
			return err
		}
		output, err := currentDevice("output")
		if err != nil {
			return err
		}
		input, err := currentDevice("input")
		if err != nil {
			return err
		}
		fmt.Printf("Output: %s\nInput: %s\n", output, input)
		return nil
	case "run":
		if len(args) != 1 {
			return errors.New("run does not accept arguments; device changes are event-driven")
		}
		if err := requireSwitchAudioSource(); err != nil {
			return err
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		return run(ctx)
	default:
		return fmt.Errorf("unknown command: %s\n%s", args[0], usage())
	}
}

func requireSwitchAudioSource() error {
	_, err := findSwitchAudioSource()
	return err
}

func usage() string {
	return fmt.Sprintf(`%s - remember and restore macOS sound devices

Usage:
  %s remember       Save current output and input
  %s status         Show current devices
  %s run             Restore devices on Core Audio changes
  %s install        Run automatically at login
  %s uninstall      Remove automatic startup

Requires: brew install switchaudio-osx`, appName, appName, appName, appName, appName, appName)
}
