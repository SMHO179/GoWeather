# GoWeather

[![Go Version](https://img.shields.io/github/go-mod/go-version/SMHO179/GoWeather)](go.mod)
[![License](https://img.shields.io/github/license/SMHO179/GoWeather)](LICENSE)
[![Stars](https://img.shields.io/github/stars/SMHO179/GoWeather)](https://github.com/SMHO179/GoWeather/stargazers)
[![API](https://img.shields.io/badge/API-Open--Meteo-blue)](https://open-meteo.com/)

Modern weather CLI and TUI in Go, powered by [Open-Meteo](https://open-meteo.com/) (no API key needed).

![GoWeather TUI demo](photo/demo.png)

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
