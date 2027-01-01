$folderDist = "dist";
$ProgressPreference = 'SilentlyContinue' # Disable Invoke-WebRequest progress bar, makes it silent and faster.

# Complain if invalid arguments were provided.
if ("beacon-chain", "validator", "client-stats" -notcontains $args[0]) {
    Write-Host @"
Usage: ./qrysm.sh1 PROCESS FLAGS.

PROCESS can be beacon-chain, validator, or client-stats.
FLAGS are the flags or arguments passed to the PROCESS.
 
Use this script to download the latest Qrysm release binaries.
Downloaded binaries are saved to .\dist
 
To specify a specific release version:
  `$env:USE_QRYSM_VERSION="v1.0.0-beta.3"
 to resume using the latest release:
  Remove-Item env:USE_QRYSM_VERSION
 
To automatically restart crashed processes:
  `$env:QRYSM_AUTORESTART=`$TRUE ; .\qrysm.sh1 beacon-chain
 to stop autorestart run:
  Remove-Item env:QRYSM_AUTORESTART
"@;

    exit 1;
}

# 64bit check.
if (-not [Environment]::Is64BitOperatingSystem) {
    Write-Host "ERROR: qrysm is only supported on 64-bit Operating Systems" -ForegroundColor Red;
    exit 1;
}

# Create directory for us to download our binaries to, if it not yet exists.
if (-not (Test-Path $folderDist)) {
    New-Item -Path . -Name $folderDist -ItemType "directory";
}

# Determine the latest release version, unless specified by $USE_QRYSM_VERSION.
if (Test-Path env:USE_QRYSM_VERSION) {
    Write-Host "Detected variable `$env:USE_QRYSM_VERSION=$env:USE_QRYSM_VERSION";
    $version = $env:USE_QRYSM_VERSION;
}
else {
    try {
        $version = (Invoke-RestMethod -Uri "https://api.github.com/repos/theQRL/qrysm/releases/latest" -ErrorAction Stop).tag_name
        if (-not $version) { throw "Missing release tag" }
        Write-Host "Using (latest) qrysm version: $version";
    }
    catch {
        Write-Host "ERROR: Failed to get the latest version:" -ForegroundColor Red;
        Write-Host "  $($_.Exception.Message)" -ForegroundColor Red;
        exit 1;
    }
}

# Make sure the binary we want to use is up to date, otherwise download (and possibly verify) it.
$fileName = "$($args[0])-$version-windows-amd64.exe";
$folderBin = "$folderDist\$fileName";

if ((Test-Path $folderBin) -and (Test-Path "$folderBin.sha3-512") -and (Test-Path "$folderBin.sig")) {
    Write-Host "$($args[0]) is up to date with version: $version" -ForegroundColor Green;
}
else {
    try {
        Write-Host "Downloading $fileName" -ForegroundColor Green;
        
        $url = "https://github.com/theQRL/qrysm/releases/download/$version/$fileName"
        foreach ($suffix in ".sha3-512", ".sig", "") {
            Invoke-WebRequest -Uri "$url$suffix" -OutFile "$folderBin$suffix" -ErrorAction Stop
        }

        Write-Host "Downloading complete!" -ForegroundColor Green;
    }
    catch {
        Write-Host "ERROR: Failed to get download $fileName`:" -ForegroundColor Red;
        Write-Host "  $($_.Exception.Message)" -ForegroundColor Red;
        exit 1;
    }
}

Write-Host "Checking SHA3-512 integrity. This Windows launcher skips GPG signature verification." -ForegroundColor Yellow
try {
    $checksum = Get-Item -LiteralPath "$folderBin.sha3-512" -ErrorAction Stop
    $hashExpected = [Text.Encoding]::ASCII.GetString([IO.File]::ReadAllBytes($checksum.FullName))
    $digest = & openssl.exe dgst -sha3-512 -r $folderBin
    if ($LASTEXITCODE -ne 0) { throw "OpenSSL failed to compute SHA3-512" }
    $hashActual = ($digest -split ' ', 2)[0]
}
catch {
    Write-Error $_
    exit 1
}
if ($hashActual -cmatch '^[0-9a-f]{128}$' -and ($hashActual + [char]10).Equals($hashExpected)) {
    Write-Host "SHA3-512 checksum matches." -ForegroundColor Green
}
elseif ((Test-Path env:QRYSM_ALLOW_UNVERIFIED_BINARIES) -and $env:QRYSM_ALLOW_UNVERIFIED_BINARIES -eq $TRUE) {
    Write-Host "WARN Failed to verify qrysm binary" -ForegroundColor Yellow;
    Write-Host "Detected `$env:QRYSM_ALLOW_UNVERIFIED_BINARIES=`$TRUE";
    Write-Host "Proceeding...";
}
else {
    Write-Host "ERROR Failed to verify qrysm binary" -ForegroundColor Red;
    Write-Host @"
Please erase downloads in the
dist directory and run this script again. Alternatively, you can use a
a prior version by specifying environment variable `$env:USE_QRYSM_VERSION
with the specific version, as desired. Example: `$env:USE_QRYSM_VERSION=v1.0.0-alpha.5
If you must wish to continue running an unverified binary, use:
`$env:QRYSM_ALLOW_UNVERIFIED_BINARIES=`$TRUE
"@;

    exit 1;
}

# Finally, start the process.
do {
    Write-Host "Starting: qrysm $($args -join ' ')";

    $argumentList = $args | Select-Object -Skip 1;

    if ($argumentList.Length -gt 0) {
        $process = Start-Process -FilePath $folderBin -ArgumentList $argumentList -NoNewWindow -PassThru -Wait;
    }
    else {
        $process = Start-Process -FilePath $folderBin -NoNewWindow -PassThru -Wait;
    }
    
    $restart = (Test-Path env:QRYSM_AUTORESTART) -and $env:QRYSM_AUTORESTART -eq $TRUE -and $process.ExitCode -ne 0;
} while ($restart)