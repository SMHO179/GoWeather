#Requires -Version 7.0
<#
.SYNOPSIS
  Bumps the GoWeather version, tags it, and pushes so the Release workflow runs.
.EXAMPLE
  ./scripts/release.ps1            # next patch version, e.g. 1.0.1
  ./scripts/release.ps1 2.0.0      # explicit version
  ./scripts/release.ps1 -DryRun    # show what would happen, change nothing
#>
param(
  [string]$Version,
  [switch]$DryRun
)

$ErrorActionPreference = 'Stop'
function Fail([string]$Message) { Write-Error $Message; exit 1 }

if (-not (Test-Path 'go.mod')) { Fail 'Run this script from the repository root.' }

$branch = git rev-parse --abbrev-ref HEAD
if ($branch -ne 'main') { Fail "Expected branch main, got '$branch'." }
if (git status --porcelain) { Fail 'Working tree is not clean. Commit or stash changes first.' }

git fetch origin main | Out-Null
if ((git rev-list --count 'origin/main..HEAD') -gt 0) { Fail 'Local main is ahead of origin/main. Push first.' }
if ((git rev-list --count 'HEAD..origin/main') -gt 0) { Fail 'Local main is behind origin/main. Pull first.' }

if ([string]::IsNullOrWhiteSpace($Version)) {
  $latest = git tag --list 'v*' --sort=-v:refname | Select-Object -First 1
  if ($latest) {
    $parts = $latest.TrimStart('v').Split('.')
    $Version = "$([int]$parts[0]).$([int]$parts[1]).$([int]$parts[2] + 1)"
  } else {
    $Version = '1.0.0'
  }
} else {
  $Version = $Version.TrimStart('v')
}

if ($Version -notmatch '^\d+\.\d+\.\d+$') { Fail "Invalid version '$Version' (expected X.Y.Z)." }
$tag = "v$Version"
if (git tag --list $tag) { Fail "Tag '$tag' already exists." }

$date = Get-Date -Format 'yyyy-MM-dd'
$versionFile = 'internal/version/version.go'
$content = Get-Content -Raw $versionFile
$content = $content -replace 'Version\s*=\s*"[^"]*"', ('Version   = "' + $Version + '"')
$content = $content -replace 'BuildDate\s*=\s*"[^"]*"', ('BuildDate = "' + $date + '"')
Set-Content -NoNewline $versionFile $content
gofmt -w $versionFile

if ($DryRun) {
  Write-Host "Dry run: would release $tag (built $date)"
  git --no-pager diff -- $versionFile
  git checkout -- $versionFile
  exit 0
}

git add $versionFile
git diff --cached --quiet -- $versionFile
if ($LASTEXITCODE -ne 0) {
  git commit -m "chore: bump version to $tag"
} else {
  Write-Host 'Version file unchanged; skipping version commit.'
}
git push origin main
git tag -a $tag -m "Release $tag"
git push origin $tag

Write-Host "Released $tag - watch https://github.com/SMHO179/GoWeather/actions"
