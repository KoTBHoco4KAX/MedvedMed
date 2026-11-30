param(
    [switch]$VerboseOutput
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$source = Join-Path $root 'tests/medved'
$target = Join-Path $root 'internal/medved'
$copied = @()

if (-not (Test-Path -LiteralPath $source)) {
    throw "Не найдена папка тестов: $source"
}

try {
    Get-ChildItem -LiteralPath $source -Filter '*_test.go' -File | ForEach-Object {
        $destination = Join-Path $target $_.Name
        Copy-Item -LiteralPath $_.FullName -Destination $destination -Force
        $copied += $destination
    }

    Push-Location $root
    try {
        if ($VerboseOutput) {
            go test -count=1 -v ./...
        } else {
            go test -count=1 ./...
        }
        $exitCode = $LASTEXITCODE
    } finally {
        Pop-Location
    }
} finally {
    foreach ($file in $copied) {
        Remove-Item -LiteralPath $file -Force -ErrorAction SilentlyContinue
    }
}

exit $exitCode
