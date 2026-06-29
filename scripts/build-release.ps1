$ErrorActionPreference = "Stop"

$projectRoot = Split-Path -Parent $PSScriptRoot
$webRoot = Join-Path $projectRoot "web"
$webDist = Join-Path $projectRoot "internal\webui\dist"
$dist = Join-Path $projectRoot "dist"

Push-Location $webRoot
try {
    pnpm install --frozen-lockfile
    pnpm test
    pnpm check
    pnpm build
} finally {
    Pop-Location
}

if (Test-Path $webDist) {
    Remove-Item -Recurse -Force $webDist
}
New-Item -ItemType Directory -Force $webDist | Out-Null
Copy-Item -Recurse (Join-Path $webRoot "build\*") $webDist

Push-Location $projectRoot
try {
    go test ./...
    New-Item -ItemType Directory -Force $dist | Out-Null

    $previousGoos = $env:GOOS
    $previousGoarch = $env:GOARCH
    try {
        $env:GOOS = "linux"
        $env:GOARCH = "amd64"
        go build -trimpath -o (Join-Path $dist "agent-linux-amd64") ./cmd/demo-agent
        $env:GOARCH = "arm64"
        go build -trimpath -o (Join-Path $dist "agent-linux-arm64") ./cmd/demo-agent
    } finally {
        $env:GOOS = $previousGoos
        $env:GOARCH = $previousGoarch
    }

    go build -trimpath -o (Join-Path $dist "demo-server.exe") ./cmd/demo-server
} finally {
    Pop-Location
}

Write-Host "Release artifacts written to $dist"
