param(
    [switch]$Slim,
    [string]$RuntimeDirectory
)

$ErrorActionPreference = 'Stop'
$repo = Split-Path -Parent $PSScriptRoot
if (-not $RuntimeDirectory) { $RuntimeDirectory = Join-Path $repo 'runtime' }
$runtimeFiles = @()
if (-not $Slim) {
    $RuntimeDirectory = (Resolve-Path -LiteralPath $RuntimeDirectory).Path
    foreach ($name in @('llama-server.exe', 'waifer-palette.gguf')) {
        if (-not (Test-Path -LiteralPath (Join-Path $RuntimeDirectory $name) -PathType Leaf)) {
            throw "Full release requires $name in $RuntimeDirectory."
        }
    }
    $runtimeFiles = @(Get-ChildItem -File -LiteralPath $RuntimeDirectory | Where-Object {
        $_.Name -in @('llama-server.exe', 'waifer-palette.gguf') -or
        $_.Extension -eq '.dll' -or $_.Name -match '^(LICENSE|NOTICE)'
    })
}

$output = Join-Path $repo 'build/bin'
$archiveName = if ($Slim) { 'waifer-windows-amd64-slim.zip' } else { 'waifer-windows-amd64.zip' }
Push-Location -LiteralPath $repo
try {
    & wails build -platform windows/amd64 -trimpath
    if ($LASTEXITCODE -ne 0) { throw 'Waifer build failed.' }

    $stage = Join-Path $output ('release-' + [guid]::NewGuid().ToString('N'))
    $stageRuntime = Join-Path $stage 'runtime'
    New-Item -ItemType Directory -Path $stageRuntime | Out-Null
    try {
        $launcher = Join-Path $output 'runtime/waifer-webui.exe'
        Copy-Item -LiteralPath $launcher -Destination $stageRuntime
        Copy-Item -LiteralPath (Join-Path $output 'waifer.exe') -Destination $stage
        Copy-Item -LiteralPath (Join-Path $repo 'LICENSE') -Destination $stage
        foreach ($file in $runtimeFiles) {
            Copy-Item -LiteralPath $file.FullName -Destination $stageRuntime
        }
        $zip = Join-Path $output $archiveName
        Compress-Archive -Path (Join-Path $stage '*') -DestinationPath $zip -Force
        Write-Output $zip
    }
    finally {
        $resolvedStage = (Resolve-Path -LiteralPath $stage).Path
        $resolvedParent = (Resolve-Path -LiteralPath $output).Path
        if ((Split-Path -Parent $resolvedStage) -eq $resolvedParent -and
            (Split-Path -Leaf $resolvedStage) -match '^release-[0-9a-f]{32}$') {
            Remove-Item -LiteralPath $resolvedStage -Recurse -Force
        }
    }
}
finally {
    Pop-Location
}
