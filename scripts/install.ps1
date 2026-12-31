[CmdletBinding()]
param(
    [string]$InstallDir = (Join-Path $env:LOCALAPPDATA "helper-tools\bin"),
    [string]$Version = ""
)

$ErrorActionPreference = "Stop"
$Repo = if ($env:HELPER_TOOLS_REPO) { $env:HELPER_TOOLS_REPO } else { "alex-my/helper-tools" }
if (-not $Version -and $env:HELPER_TOOLS_VERSION) { $Version = $env:HELPER_TOOLS_VERSION }

if (-not $Version) {
    $release = Invoke-RestMethod "https://api.github.com/repos/$Repo/releases/latest"
} else {
    $release = Invoke-RestMethod "https://api.github.com/repos/$Repo/releases/tags/$Version"
}
$Version = $release.tag_name
if (-not $Version) { throw "Could not determine the latest release." }

$arch = switch ($env:PROCESSOR_ARCHITEW6432) {
    "ARM64" { "arm64"; break }
    "AMD64" { "amd64"; break }
    default {
        switch ($env:PROCESSOR_ARCHITECTURE) {
            "ARM64" { "arm64"; break }
            "AMD64" { "amd64"; break }
            default { throw "Unsupported CPU architecture: $env:PROCESSOR_ARCHITECTURE" }
        }
    }
}

$asset = "helper-tools_${Version}_windows_${arch}.zip"
$baseUrl = "https://github.com/$Repo/releases/download/$Version"
$tempDir = Join-Path ([IO.Path]::GetTempPath()) ("helper-tools-" + [guid]::NewGuid())
New-Item -ItemType Directory -Path $tempDir | Out-Null
try {
    $archive = Join-Path $tempDir $asset
    Invoke-WebRequest "$baseUrl/$asset" -OutFile $archive
    $sums = (Invoke-WebRequest "$baseUrl/SHA256SUMS").Content
    $line = $sums -split "`n" | Where-Object { $_ -match "\s$([regex]::Escape($asset))$" } | Select-Object -First 1
    if (-not $line) { throw "Checksum not found for $asset." }
    $expected = ($line -split '\s+')[0].ToLowerInvariant()
    $actual = (Get-FileHash $archive -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($expected -ne $actual) { throw "Checksum verification failed." }

    $extractDir = Join-Path $tempDir "extract"
    Expand-Archive -LiteralPath $archive -DestinationPath $extractDir -Force
    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    Copy-Item (Join-Path $extractDir "h.exe") (Join-Path $InstallDir "h.exe") -Force

    $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
    $pathEntries = @($userPath -split ';' | Where-Object { $_ })
    if ($pathEntries -notcontains $InstallDir) {
        [Environment]::SetEnvironmentVariable("Path", (($pathEntries + $InstallDir) -join ';'), "User")
        Write-Host "Added $InstallDir to the user PATH. Open a new terminal to use h.exe."
    }
    Write-Host "Installed $InstallDir\h.exe ($Version)"
}
finally {
    Remove-Item $tempDir -Recurse -Force -ErrorAction SilentlyContinue
}