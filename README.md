# GoWeather

Modern weather CLI and TUI in Go, powered by [Open-Meteo](https://open-meteo.com/) (no API key needed).

## Install

```bash
go build -o goweather .
```

## Usage

```bash
goweather current London
goweather forecast Berlin 5
goweather current Tokyo --units imperial
goweather current Paris --json
goweather tui                       # interactive UI (or just `goweather`)
```

Set `GOWEATHER_CITY` to skip the city argument.

## Develop

```bash
go test ./...
```

BSD 2-Clause licensed.
