# skinCli

Terminal Minecraft profile viewer showing username history, a 6-plane orthographic skin render, cape toggle, and head integration for fastfetch/neofetch.

## Features

- Resolves player profiles by username or UUID via Mojang Services API (with PlayerDB fallback) and loads username history via Laby.net.
- Renders skins in TrueColor half-blocks (`2x` subpixel mode with `+0.5px` 2nd-layer protrusion, automatic `1x` fallback in small terminals, `64x64` and `64x32` skins, Classic and Slim arms).
- Supports all 6 orthographic planes via a View Cube (`FRONT`, `RIGHT`, `BACK`, `LEFT`, `TOP`, `BOT`) and toggles capes on the back view.
- Interactive settings menu (`skinCli config` or `s`) with a 5x5 HSL background color cube, scale mode, date format, and frame border toggle persisted to `~/.config/skinCli/config.json`.
- Applies a player's head directly as the logo in `fastfetch` or `neofetch` configs.

## Installation

### Prebuilt binaries

Download the binary for your OS and architecture from [Releases](https://github.com/florentem/skinCli/releases), rename it to `skinCli` (`skinCli.exe` on Windows), make it executable (`chmod +x skinCli` on Linux/macOS), and move it to a directory in `PATH`.

### Build from source

Requires Go 1.26+.

```sh
go install github.com/florentem/skinCli@latest
```

Or build manually:

```sh
git clone https://github.com/florentem/skinCli.git
cd skinCli
go build -o skinCli .
```

## Usage

```sh
skinCli <username|uuid>
skinCli config
skinCli apply <fastfetch|neofetch> <username|uuid> [--scale 1..4] [--view front|right|back|left] [--no-overlay] [--bg]
```

### One-shot apply (without installing)

Downloads the release binary to a temporary directory, verifies SHA256, runs `apply`, and removes the binary afterwards.

Linux / macOS (`bash`):

```sh
curl -fsSL https://raw.githubusercontent.com/florentem/skinCli/main/apply.sh | bash -s -- fastfetch <username|uuid>
```

Windows (`PowerShell`):

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/florentem/skinCli/main/apply.ps1))) fastfetch <username|uuid>
```

## Controls

Hotkeys work on both QWERTY and Russian (ЙЦУКЕН) layouts.

- Viewer: `Left`/`Right`/`Up`/`Down` rotate view cube, `PgUp`/`PgDn` scroll history, `o` or `Space` toggle 2nd layer, `c` toggle cape, `s` settings, `q` / `Esc` quit.
- Settings: `Up`/`Down` select option, `Left`/`Right` change value, `i`/`k`/`j`/`l` adjust background brightness and hue, `u`/`o` adjust saturation, `r` reset defaults, `q` / `Esc` exit.
