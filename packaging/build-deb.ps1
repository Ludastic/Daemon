param(
    [string]$Version = "0.1.0",
    [ValidateSet("amd64", "arm64")]
    [string]$Architecture = "amd64",
    [string]$OutputDir = "dist"
)

$ErrorActionPreference = "Stop"

$rootDir = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$distDir = Join-Path $rootDir $OutputDir
$stageDir = Join-Path $distDir ("pkgroot\workstation-agent_{0}_{1}" -f $Version, $Architecture)
$packagePath = Join-Path $distDir ("workstation-agent_{0}_{1}.deb" -f $Version, $Architecture)

$goArch = switch ($Architecture) {
    "amd64" { "amd64" }
    "arm64" { "arm64" }
}

New-Item -ItemType Directory -Force -Path $distDir | Out-Null
if (Test-Path $stageDir) {
    Remove-Item -Recurse -Force $stageDir
}

$dirs = @(
    "DEBIAN",
    "usr/bin",
    "usr/lib/systemd/system",
    "etc/workstation-agent",
    "usr/share/doc/workstation-agent"
)

foreach ($dir in $dirs) {
    New-Item -ItemType Directory -Force -Path (Join-Path $stageDir $dir) | Out-Null
}

$controlTemplate = Get-Content (Join-Path $rootDir "packaging/debian/DEBIAN/control.tmpl") -Raw
$control = $controlTemplate.Replace("__VERSION__", $Version).Replace("__ARCH__", $Architecture)
Set-Content -Path (Join-Path $stageDir "DEBIAN/control") -Value $control -NoNewline

Copy-Item (Join-Path $rootDir "packaging/debian/DEBIAN/conffiles") (Join-Path $stageDir "DEBIAN/conffiles")
Copy-Item (Join-Path $rootDir "packaging/debian/DEBIAN/postinst") (Join-Path $stageDir "DEBIAN/postinst")
Copy-Item (Join-Path $rootDir "packaging/debian/DEBIAN/prerm") (Join-Path $stageDir "DEBIAN/prerm")
Copy-Item (Join-Path $rootDir "packaging/debian/DEBIAN/postrm") (Join-Path $stageDir "DEBIAN/postrm")
Copy-Item (Join-Path $rootDir "configs/config.example.yaml") (Join-Path $stageDir "etc/workstation-agent/config.yaml")
Copy-Item (Join-Path $rootDir "packaging/workstation-agent.service") (Join-Path $stageDir "usr/lib/systemd/system/workstation-agent.service")
Copy-Item (Join-Path $rootDir "README.md") (Join-Path $stageDir "usr/share/doc/workstation-agent/README.md")

$previousGoos = $env:GOOS
$previousGoarch = $env:GOARCH
$env:GOOS = "linux"
$env:GOARCH = $goArch
Push-Location $rootDir
try {
    & go build -trimpath -ldflags="-s -w" -o (Join-Path $stageDir "usr/bin/workstation-agent") ./cmd/agent
}
finally {
    Pop-Location
    $env:GOOS = $previousGoos
    $env:GOARCH = $previousGoarch
}

$dpkgDeb = Get-Command dpkg-deb -ErrorAction SilentlyContinue
if ($dpkgDeb) {
    & $dpkgDeb.Source --root-owner-group --build $stageDir $packagePath
    Write-Host "Built package: $packagePath"
    exit 0
}

Write-Warning "dpkg-deb is not available in this environment. Staged package root created at: $stageDir"
Write-Warning "Run packaging/build-deb.sh on Debian/Ubuntu or install dpkg-deb to produce the final .deb file."
