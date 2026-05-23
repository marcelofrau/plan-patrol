param(
    [string]$VersionFile = "version.txt",
    [string]$OutputDir = "dist",
    [string]$AppName = "PlanPatrol"
)

if (-not (Test-Path $VersionFile)) {
    Write-Error "Version file not found: $VersionFile"
    exit 1
}

$version = (Get-Content $VersionFile -Raw).Trim()
if (-not $version) {
    Write-Error "Version file is empty"
    exit 1
}

if (-not (Test-Path $OutputDir)) {
    New-Item -ItemType Directory -Path $OutputDir -Force | Out-Null
} else {
    Remove-Item -Path "$OutputDir\*" -Recurse -Force
}

$rcFile = "resource.rc"
$ldflags = "-H=windowsgui -X main.version=$version"
$env:GOOS = "windows"

function Build-Arch {
    param([string]$Arch, [string]$GOARCH, [string]$WindresTarget)

    $binaryName = "${AppName}-v${version}-${Arch}.exe"
    $outputPath = Join-Path $OutputDir $binaryName

    Write-Host "Building $binaryName ..." -ForegroundColor Cyan
    $env:GOARCH = $GOARCH

    $sysoFile = "resource.syso"
    if (Test-Path $rcFile) {
        windres -i $rcFile -o $sysoFile -O coff --target=$WindresTarget
        if ($LASTEXITCODE -ne 0) {
            Write-Error "Failed to compile icon resource for $Arch"
            exit 1
        }
    }

    go build -ldflags $ldflags -o $outputPath
    $exitCode = $LASTEXITCODE

    if (Test-Path $sysoFile) {
        Remove-Item $sysoFile
    }

    if ($exitCode -ne 0) {
        Write-Error "Build failed for $Arch"
        exit 1
    }

    Write-Host "  -> $outputPath" -ForegroundColor Green
}

Build-Arch -Arch "win64" -GOARCH "amd64" -WindresTarget "pe-x86-64"
Build-Arch -Arch "win32" -GOARCH "386" -WindresTarget "pe-i386"

Write-Host "`nAll builds complete!" -ForegroundColor Green
