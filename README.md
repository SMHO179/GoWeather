# GoWeather

[![Go Version](https://img.shields.io/github/go-mod/go-version/SMHO179/GoWeather)](go.mod)
[![License](https://img.shields.io/github/license/SMHO179/GoWeather)](LICENSE)
[![Stars](https://img.shields.io/github/stars/SMHO179/GoWeather)](https://github.com/SMHO179/GoWeather/stargazers)
[![API](https://img.shields.io/badge/API-Open--Meteo-blue)](https://open-meteo.com/)

Modern weather CLI and TUI in Go, powered by [Open-Meteo](https://open-meteo.com/) (no API key needed).

![GoWeather TUI demo](assets/demo.png)

## Install

```bash
go build -o goweather .
```

### Windows 11

Install [Go 1.27.4+](https://go.dev/dl/), then install from GitHub using **PowerShell**:

```powershell
go install github.com/SMHO179/GoWeather@latest
setx PATH "$env:PATH;$env:USERPROFILE\go\bin"
```

If you use **cmd.exe**, run this instead:

```cmd
setx PATH "%PATH%;%USERPROFILE%\go\bin"
```

Reopen the terminal and verify:

```powershell
goweather version
goweather current London
```

Or build from source:

```powershell
git clone https://github.com/SMHO179/GoWeather.git
cd GoWeather
go build -o goweather.exe .
.\goweather.exe current London
```

Optional default city: `setx GOWEATHER_CITY London`. Windows Terminal is
recommended for colors and emoji. Update later with
`go install github.com/SMHO179/GoWeather@latest`.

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
