# AudioAnchor

AudioAnchor keeps your preferred macOS audio input and output selected. If macOS
changes a device, it restores the devices you last saved once they are available
again.

## What it does

- Saves the currently selected input and output device names.
- Uses macOS Core Audio change notifications for default input/output changes and
  audio-device connections; it does not poll on a timer.
- Restores saved choices as soon as macOS reports a relevant device change.
- Waits for a saved device when it is disconnected, instead of repeatedly trying
  to select a device that is not available.
- Can run as a macOS login background service, so Terminal or VS Code does not
  need to stay open.

AudioAnchor does not contain device-specific names. It remembers one input/output
pair at a time. To use a different headset or microphone as your preference,
connect and select it, then run `remember` again.

## Requirements

- macOS
- Go 1.27 or later
- Xcode Command Line Tools (for cgo and Core Audio)
- [SwitchAudioSource](https://github.com/deweller/switchaudio-osx)

Install the audio-device utility with Homebrew:

```sh
brew install switchaudio-osx
```

## Build

From the project directory:

```sh
go build -o audio-anchor ./cmd/audio-anchor
```

## Quick start

Select the input and output devices you want to keep in macOS, then save them:

```sh
./audio-anchor remember
```

Run AudioAnchor in the foreground to try it:

```sh
./audio-anchor status
./audio-anchor run
```

Press `Ctrl+C` to stop the foreground process. AudioAnchor registers native
Core Audio listeners for default input/output changes and device-list changes,
so it doesn't wake periodically to poll.

## Run automatically at login

Install the macOS LaunchAgent:

```sh
./audio-anchor install
```

This copies the executable to `~/.local/bin/audio-anchor` and starts it for your
macOS user. It runs independently of your terminal and editor and starts again
when you log in. Rebuild and run `install` again to update the installed copy
after changing the code.

Remove the background service with:

```sh
./audio-anchor uninstall
```

The service log is at `~/Library/Logs/audio-anchor.log`.

## Settings

AudioAnchor stores the remembered names at:

```text
~/Library/Application Support/audio-anchor/settings.json
```

Existing settings from the previous `sound-control` name are read automatically.
Running `remember` saves the settings in AudioAnchor's new settings directory.

## License

No license has been added yet. Add a license before redistributing this project
if you want to specify terms for reuse.
