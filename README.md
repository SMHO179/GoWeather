# GoWeather Wiki

[![Go Version](https://img.shields.io/github/go-mod/go-version/SMHO179/GoWeather?style=flat-square)](https://github.com/SMHO179/GoWeather/blob/main/go.mod)
[![License](https://img.shields.io/github/license/SMHO179/GoWeather?style=flat-square)](https://github.com/SMHO179/GoWeather/blob/main/LICENSE)
[![Stars](https://img.shields.io/github/stars/SMHO179/GoWeather?style=flat-square)](https://github.com/SMHO179/GoWeather/stargazers)
[![API](https://img.shields.io/badge/API-Open--Meteo-blue?style=flat-square)](https://open-meteo.com/)

This branch hosts the static documentation site for [GoWeather](https://github.com/SMHO179/GoWeather), deployed with Vercel. The application source code lives on the [**main branch**](https://github.com/SMHO179/GoWeather/tree/main).

![GoWeather TUI demo](assets/demo.png)

## Links

- [Source code — main branch](https://github.com/SMHO179/GoWeather/tree/main)
- [Install & usage instructions](https://github.com/SMHO179/GoWeather/blob/main/README.md)
- [Issues](https://github.com/SMHO179/GoWeather/issues)
- [Vercel deployment guide](DEPLOY.md)

## Site files

| File | Purpose |
| --- | --- |
| `index.html` | Documentation page |
| `styles.css` | Styling and light/dark themes |
| `script.js` | Theme toggle, copy buttons, nav highlighting |
| `assets/demo.png` | TUI screenshot |
| `vercel.json` | Vercel clean URLs and cache headers |

## Local preview

No build step is required — open `index.html` in a browser, or use Vercel CLI:

```bash
npm i -g vercel
vercel
```

See [DEPLOY.md](DEPLOY.md) for production deployment settings.
