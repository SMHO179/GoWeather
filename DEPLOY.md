# Wiki site deployment

This branch contains a dependency-free static site for the GoWeather documentation.
There is no build step — Vercel serves `index.html` directly.

## Files

| File | Purpose |
| --- | --- |
| `index.html` | Page content |
| `styles.css` | Styling and light/dark themes |
| `script.js` | Theme toggle, copy buttons, nav highlighting |
| `assets/demo.png` | TUI screenshot |
| `vercel.json` | Vercel clean URLs and cache headers |

## Deploy with Vercel

1. In Vercel, choose **Add New → Project** and import `SMHO179/GoWeather`.
2. Set the production branch to `wiki` (or deploy this branch manually).
3. Use these settings:
   - Framework Preset: **Other / Static**
   - Root Directory: `./`
   - Build Command: *(empty)*
   - Output Directory: `./`
4. Click **Deploy**.

## Deploy with the Vercel CLI

```bash
npm i -g vercel
git checkout wiki
vercel --prod
```

After deployment you can attach a custom domain in Vercel → Project → Settings → Domains.
