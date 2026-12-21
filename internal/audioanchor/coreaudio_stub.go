//go:build !darwin || !cgo

package audioanchor

import "errors"

func watchAudioDeviceChanges() (<-chan struct{}, func() error, error) {
	return nil, nil, errors.New("Core Audio device notifications require macOS with cgo enabled")
}
