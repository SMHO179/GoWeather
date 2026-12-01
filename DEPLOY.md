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
   - Framework Preset: **Other** (`null` in `vercel.json`)
   - Root Directory: `./`
   - Build Command: *(empty)*
   - Install Command: *(empty)*
   - Output Directory: `.`
4. Click **Deploy**.

`vercel.json` pins these values, but the dashboard settings take precedence —
set them there too if you see a 500.

## Deploy with the Vercel CLI

```bash
npm i -g vercel
git checkout wiki
vercel --prod
```

After deployment you can attach a custom domain in Vercel → Project → Settings → Domains.

## Troubleshooting `500 FUNCTION_INVOCATION_FAILED`

This means Vercel treated a request as a serverless function instead of a static
file. Fix it by:

1. Deploying the **`wiki`** branch — `main` contains the Go app and has no `index.html`.
2. Setting Framework Preset to **Other** (not Go/auto-detected) in
   Project Settings → Build & Development.
3. Leaving Build Command and Install Command empty, Output Directory as `.`.
4. Redeploying after the change, then checking the deployment/Function logs if it
   still fails.
