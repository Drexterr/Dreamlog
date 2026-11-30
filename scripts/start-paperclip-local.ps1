$ErrorActionPreference = 'Stop'

# Paperclip loads .env from its working directory. Start in the instance folder
# so Dream's Docker database URL cannot override Paperclip's embedded database.
$instancePath = Join-Path $env:USERPROFILE '.paperclip\instances\default'
$cliPath = Join-Path $env:APPDATA 'npm\node_modules\paperclipai\dist\index.js'
if (!(Test-Path -LiteralPath (Join-Path $instancePath 'config.json'))) {
    throw "Paperclip instance configuration is missing: $instancePath"
}
if (!(Test-Path -LiteralPath $cliPath)) {
    throw "Installed Paperclip launcher is missing: $cliPath"
}

$previousDatabaseUrl = $env:DATABASE_URL
Push-Location -LiteralPath $instancePath
try {
    $env:DATABASE_URL = $null
    & node $cliPath run --no-repair
    if ($LASTEXITCODE -ne 0) { throw "Paperclip exited with code $LASTEXITCODE" }
}
finally {
    $env:DATABASE_URL = $previousDatabaseUrl
    Pop-Location
}
