# GoWeather

A modern weather CLI and TUI written in Go, powered by the free
[Open-Meteo](https://open-meteo.com/) API (no API key required).

## Install

```bash
go build -o goweather .
```

## Usage

```bash
goweather current London             # current conditions
goweather now Berlin                 # alias for current
goweather forecast "New York" 5      # 5-day forecast
goweather current Tokyo --units imperial
goweather current Paris --json
goweather tui                        # interactive UI (aliases: ui, interactive)
goweather                            # no command also opens the TUI
goweather version
```

## Interactive TUI

The TUI shows current conditions plus a 5-day forecast, and searches cities live.

| Key | Action |
| --- | --- |
| `enter` | Search for the typed city |
| `u` | Toggle metric/imperial and refresh |
| `r` | Refresh current location |
| `esc` | Clear input, or quit when input is empty |
| `ctrl+c` | Quit |

`u` and `r` only act when the search input is empty, so they can be typed in city
names normally. If `GOWEATHER_CITY` is set, the TUI loads that city on startup.

Global flags:

| Flag | Description |
| --- | --- |
| `-u, --units` | `metric` (default) or `imperial` |
| `--json` | Emit machine-readable JSON |
| `--no-color` | Disable ANSI colors (also honors `NO_COLOR`) |

Set `GOWEATHER_CITY` to avoid typing the city every time:

```bash
export GOWEATHER_CITY=London
goweather current
goweather forecast 5
```

## Releases

Pushing a `v*` tag (for example `v1.2.0`) runs `.github/workflows/release.yml`.
It builds and attaches to a GitHub Release:

- `goweather_<version>_windows_amd64.zip` and `_arm64.zip` (exe + README + LICENSE)
- `goweather_<version>_amd64.deb` and `_arm64.deb`
- `SHA256SUMS`

The workflow can also be started manually from the Actions tab with any existing tag.

## Build with version info

```bash
go build -ldflags "-X github.com/SMHO179/GoWeather/internal/version.Version=1.2.0 -X github.com/SMHO179/GoWeather/internal/version.BuildDate=$(date +%F)" -o goweather .
```

## Layout

```
main.go                 entry point
cmd/                    cobra commands
internal/geocoding/     city name -> coordinates
internal/weather/       Open-Meteo forecast client + WMO codes
internal/output/        styled terminal and JSON rendering
internal/tui/           Bubble Tea interactive interface
internal/version/       build metadata
```
