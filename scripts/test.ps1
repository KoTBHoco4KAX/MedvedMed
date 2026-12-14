param(
    [switch]$VerboseOutput
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$groups = @(
    @{ Source = (Join-Path $root 'tests/app'); Target = (Join-Path $root 'internal/app') },
    @{ Source = (Join-Path $root 'tests/config'); Target = (Join-Path $root 'internal/config') },
    @{ Source = (Join-Path $root 'tests/telegram'); Target = (Join-Path $root 'internal/telegram') }
)
$copied = @()

foreach ($group in $groups) {
    if (-not (Test-Path -LiteralPath $group.Source)) {
        throw "Не найдена папка тестов: $($group.Source)"
    }
}

try {
    foreach ($group in $groups) {
        Get-ChildItem -LiteralPath $group.Source -Filter '*_test.go' -File | ForEach-Object {
            $destination = Join-Path $group.Target $_.Name
            Copy-Item -LiteralPath $_.FullName -Destination $destination -Force
            $copied += $destination
        }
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
