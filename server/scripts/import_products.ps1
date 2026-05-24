param(
    [string]$JsonPath = "..\\..\\Json.json"
)

$root = Split-Path -Parent $PSScriptRoot
$resolvedJson = Resolve-Path (Join-Path $PSScriptRoot $JsonPath)

if (-not $env:DATABASE) {
    Write-Error "DATABASE environment variable is not set."
    exit 1
}

Push-Location $root
try {
    go run .\cmd\import-products $resolvedJson
}
finally {
    Pop-Location
}
