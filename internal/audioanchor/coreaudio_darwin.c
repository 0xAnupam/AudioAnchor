#include <CoreAudio/CoreAudio.h>

extern void audioAnchorDeviceChanged(void);

static const AudioObjectPropertyAddress listener_addresses[] = {
    {kAudioHardwarePropertyDefaultOutputDevice,
     kAudioObjectPropertyScopeGlobal,
     kAudioObjectPropertyElementMain},
    {kAudioHardwarePropertyDefaultInputDevice,
     kAudioObjectPropertyScopeGlobal,
     kAudioObjectPropertyElementMain},
    {kAudioHardwarePropertyDevices,
     kAudioObjectPropertyScopeGlobal,
     kAudioObjectPropertyElementMain},
};

static UInt32 registered_listener_count = 0;

static OSStatus audio_anchor_property_changed(
    AudioObjectID object_id,
    UInt32 number_addresses,
    const AudioObjectPropertyAddress addresses[],
    void *client_data) {
    audioAnchorDeviceChanged();
    return noErr;
}

int audio_anchor_start_listeners(void) {
    const UInt32 address_count =
        sizeof(listener_addresses) / sizeof(listener_addresses[0]);

    for (UInt32 i = 0; i < address_count; i++) {
        OSStatus status = AudioObjectAddPropertyListener(
            kAudioObjectSystemObject,
            &listener_addresses[i],
            audio_anchor_property_changed,
            NULL);
        if (status != noErr) {
            while (registered_listener_count > 0) {
                registered_listener_count--;
                AudioObjectRemovePropertyListener(
                    kAudioObjectSystemObject,
                    &listener_addresses[registered_listener_count],
                    audio_anchor_property_changed,
                    NULL);
            }
            return status;
        }
        registered_listener_count++;
    }

    return noErr;
}

int audio_anchor_stop_listeners(void) {
    OSStatus first_error = noErr;
    while (registered_listener_count > 0) {
        registered_listener_count--;
        OSStatus status = AudioObjectRemovePropertyListener(
            kAudioObjectSystemObject,
            &listener_addresses[registered_listener_count],
            audio_anchor_property_changed,
            NULL);
        if (first_error == noErr && status != noErr) {
            first_error = status;
        }
    }
    return first_error;
}
