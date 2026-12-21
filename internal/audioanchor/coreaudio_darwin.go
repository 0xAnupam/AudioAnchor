//go:build darwin && cgo

package audioanchor

/*
#cgo LDFLAGS: -framework CoreAudio
int audio_anchor_start_listeners(void);
int audio_anchor_stop_listeners(void);
*/
import "C"

import "fmt"

var audioDeviceChanges = make(chan struct{}, 1)

//export audioAnchorDeviceChanged
func audioAnchorDeviceChanged() {
	select {
	case audioDeviceChanges <- struct{}{}:
	default:
	}
}

func watchAudioDeviceChanges() (<-chan struct{}, func() error, error) {
	if status := C.audio_anchor_start_listeners(); status != 0 {
		return nil, nil, fmt.Errorf("register Core Audio listeners: OSStatus %d", int32(status))
	}
	return audioDeviceChanges, func() error {
		if status := C.audio_anchor_stop_listeners(); status != 0 {
			return fmt.Errorf("remove Core Audio listeners: OSStatus %d", int32(status))
		}
		return nil
	}, nil
}
