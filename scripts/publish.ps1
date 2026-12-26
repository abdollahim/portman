# scripts/publish.ps1 - run from the project root
#   .\scripts\publish.ps1                   publish every local tag that has no GitHub release
#   .\scripts\publish.ps1 -Tag v0.7.8       publish one tag (build, checksum, notes, upload)
#   .\scripts\publish.ps1 -NotesOnly        rewrite notes of existing releases (no build, no upload)
#   .\scripts\publish.ps1 -NotesOnly -Tag v0.7.0
param(
    [string]$Tag = "",
    [switch]$NotesOnly
)
$ErrorActionPreference = "Stop"

Set-Location -Path (Join-Path $PSScriptRoot "..")

$remote = git remote get-url origin
$repo = [regex]::Match($remote, "github\.com[:/](.+?)(\.git)?$").Groups[1].Value
$dist = "dist"
New-Item -ItemType Directory -Force -Path $dist | Out-Null

# Local version tags, oldest first (version order, so v0.7.10 comes after v0.7.9)
$allTags   = @(git tag --list "v*" --sort=v:refname)
$published = @(gh release list --repo $repo --limit 200 --json tagName --jq '.[].tagName')

if ($NotesOnly) {
    if ($Tag) { $targets = @($Tag) }
    else      { $targets = @($allTags | Where-Object { $published -contains $_ }) }
} elseif ($Tag) {
    $targets = @($Tag)
} else {
    $targets = @($allTags | Where-Object { $published -notcontains $_ })
}

if ($targets.Count -eq 0) { Write-Host "Nothing to do."; exit 0 }
Write-Host "Will process: $($targets -join ', ')"

# The changelog section for this exact version, without its heading line
function Get-ChangelogBody($changelog, $v) {
    $m = [regex]::Match($changelog, "(?s)## \[$([regex]::Escape($v))\].*?(?=\r?\n## \[|\z)")
    if (-not $m.Success) { return "No changelog section for $v." }
    $parts = $m.Value -split "`r?`n", 2
    if ($parts.Count -lt 2) { return "" }
    return $parts[1].Trim()
}

# The tag right before this one in version order, for the compare link
function Get-PreviousTag($tag) {
    $i = [array]::IndexOf($allTags, $tag)
    if ($i -gt 0) { return $allTags[$i - 1] }
    return $null
}

# Checksum rows computed from local files (used when building)
function Get-ChecksumRows($files) {
    $rows = @()
    foreach ($f in $files) {
        $h = (Get-FileHash -Algorithm SHA256 $f).Hash.ToLower()
        $rows += '| `' + (Split-Path $f -Leaf) + '` | `' + $h + '` |'
    }
    return $rows
}

# Checksum rows from the digests GitHub already stores (used by -NotesOnly)
function Get-ReleaseDigestRows($tag) {
    $rows = @()
    $lines = @(gh release view $tag --repo $repo --json assets --jq '.assets[] | [.name, .digest] | @tsv')
    foreach ($line in $lines) {
        $parts = $line -split "`t"
        if ($parts.Count -lt 2 -or -not $parts[1]) { continue }
        $h = $parts[1] -replace '^sha256:', ''
        $rows += '| `' + $parts[0] + '` | `' + $h + '` |'
    }
    return $rows
}

function New-ReleaseNotes($tag, $commit, $built, $body, $checksumRows) {
    $prev = Get-PreviousTag $tag
    $lines = @()
    $lines += "Commit ``$commit`` · built $built"
    $lines += ""
    $lines += $body
    if (@($checksumRows).Count -gt 0) {
        $lines += ""
        $lines += "### Downloads and SHA-256"
        $lines += "| File | SHA-256 |"
        $lines += "|---|---|"
        $lines += @($checksumRows)
    }
    if ($prev) {
        $lines += ""
        $lines += "Full changes: https://github.com/$repo/compare/$prev...$tag"
    }
    return ($lines -join "`n")
}

# Writes the notes to dist\notes-<version>.md (UTF-8 without BOM) and returns the path
function Save-Notes($tag, $text) {
    $file = Join-Path $dist ("notes-" + $tag.TrimStart("v") + ".md")
    [System.IO.File]::WriteAllText((Join-Path (Get-Location) $file), $text, (New-Object System.Text.UTF8Encoding $false))
    return $file
}

$changelog = (git show master:CHANGELOG.md) -join "`n"
$current = git rev-parse --abbrev-ref HEAD

foreach ($tag in $targets) {
    $v = $tag.TrimStart("v")
    Write-Host "=== $tag ==="

    $commit = git rev-parse --short "$tag^{commit}"
    $built  = (git log -1 --format=%cd --date=format-local:"%Y-%m-%dT%H:%M:%SZ" "$tag" 2>$null)
    if (-not $built) { $built = (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ") }
    $body = Get-ChangelogBody $changelog $v

    if ($NotesOnly) {
        if ($published -notcontains $tag) { Write-Host "no release for $tag, skipped"; continue }
        $text = New-ReleaseNotes $tag $commit $built $body (Get-ReleaseDigestRows $tag)
        $file = Save-Notes $tag $text
        gh release edit $tag --repo $repo --title "portman $tag" --notes-file $file
        Write-Host "notes updated: $tag"
        continue
    }

    $ldflags = "-s -w -X main.version=$v -X main.commit=$commit -X main.date=$built"
    $win   = "$dist\portman-$v-windows-amd64.exe"
    $linux = "$dist\portman-$v-linux-amd64"

    # Gate: vet, format, tests, all on the tagged commit
    $current = git rev-parse --abbrev-ref HEAD
    git checkout -q $tag
    try {
        go vet ./...
        if ($LASTEXITCODE -ne 0) { throw "go vet failed for $tag" }
        $unformatted = gofmt -l .
        if ($unformatted) { throw "gofmt needed for $tag" }
        go test -count=1 ./...
        if ($LASTEXITCODE -ne 0) { throw "go test failed for $tag" }

        $env:CGO_ENABLED = "0"
        $env:GOOS = "windows"; $env:GOARCH = "amd64"
        go build -trimpath -ldflags $ldflags -o $win ./cmd/portman
        $w = $LASTEXITCODE
        $env:GOOS = "linux"; $env:GOARCH = "amd64"
        go build -trimpath -ldflags $ldflags -o $linux ./cmd/portman
        $l = $LASTEXITCODE
    } finally {
        Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED -ErrorAction SilentlyContinue
        git checkout -q $current
    }

    if ($w -eq 0 -and $l -eq 0) {
        $assets = @($win, $linux)
        $text = New-ReleaseNotes $tag $commit $built $body (Get-ChecksumRows $assets)
        $file = Save-Notes $tag $text
        gh release create $tag --repo $repo --title "portman $tag" --notes-file $file @assets
    } else {
        Write-Host "build failed for $tag, creating notes-only release"
        $text = New-ReleaseNotes $tag $commit $built $body @()
        $file = Save-Notes $tag $text
        gh release create $tag --repo $repo --title "portman $tag" --notes-file $file
    }
}