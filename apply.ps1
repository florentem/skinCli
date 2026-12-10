$ErrorActionPreference = 'Stop'

$repo = 'florentem/skinCli'
$baseUrl = "https://github.com/$repo/releases/latest/download"

$arch = $null
try {
    $osArch = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString().ToLowerInvariant()
    if ($osArch -eq 'x64') { $arch = 'amd64' }
    elseif ($osArch -eq 'arm64') { $arch = 'arm64' }
} catch {}

if (-not $arch) {
    switch ($env:PROCESSOR_ARCHITECTURE.ToUpperInvariant()) {
        'AMD64' { $arch = 'amd64' }
        'ARM64' { $arch = 'arm64' }
    }
}

if (-not $arch) {
    throw "Unsupported Windows architecture: $env:PROCESSOR_ARCHITECTURE"
}

$asset = "skinCli-windows-$arch.exe"
$tmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ("skinCli-" + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $tmpDir | Out-Null

try {
    $binPath = Join-Path $tmpDir $asset
    $sumsPath = Join-Path $tmpDir 'SHA256SUMS.txt'

    Invoke-WebRequest -UseBasicParsing -Uri "$baseUrl/$asset" -OutFile $binPath
    Invoke-WebRequest -UseBasicParsing -Uri "$baseUrl/SHA256SUMS.txt" -OutFile $sumsPath

    $expected = $null
    foreach ($line in (Get-Content -LiteralPath $sumsPath)) {
        if ($line -match '^\s*([0-9a-fA-F]{64})\s+\*?(.+?)\s*$') {
            if ($Matches[2] -eq $asset) {
                $expected = $Matches[1].ToLowerInvariant()
                break
            }
        }
    }
    if (-not $expected) {
        throw "Checksum entry for $asset not found in SHA256SUMS.txt"
    }

    $actual = (Get-FileHash -LiteralPath $binPath -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($actual -ne $expected) {
        throw "Checksum mismatch for $asset"
    }

    & $binPath apply @args
    if ($LASTEXITCODE -ne 0) {
        exit $LASTEXITCODE
    }
} finally {
    Remove-Item -LiteralPath $tmpDir -Recurse -Force -ErrorAction SilentlyContinue
}
