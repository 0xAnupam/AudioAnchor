package audioanchor

import (
	"context"
	"fmt"
	"os"
)

func run(ctx context.Context) error {
	settings, err := loadRememberedSettings()
	if err != nil {
		return fmt.Errorf("load remembered settings (run '%s remember' first): %w", appName, err)
	}

	changes, stopListening, err := watchAudioDeviceChanges()
	if err != nil {
		return err
	}
	defer func() {
		if err := stopListening(); err != nil {
			fmt.Fprintf(os.Stderr, "Could not stop Core Audio listeners: %v\n", err)
		}
	}()

	fmt.Printf("Listening for Core Audio device changes; output=%q input=%q\n", settings.Output, settings.Input)
	if err := restorePreferredDevices(settings); err != nil {
		fmt.Fprintf(os.Stderr, "Could not restore audio devices: %v\n", err)
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-changes:
			if err := restorePreferredDevices(settings); err != nil {
				fmt.Fprintf(os.Stderr, "Could not restore audio devices: %v\n", err)
			}
		}
	}
}
