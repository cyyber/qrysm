@echo off

SetLocal EnableDelayedExpansion & REM All variables are set local to this run & expanded at execution time rather than at parse time (tip: echo !output!)

set THEQRL_SIGNING_KEY=0AE0051D647BA3C1A917AF4072E33E4DF1A5036E

REM Complain if invalid arguments were provided.
for %%a in (beacon-chain validator client-stats) do (
    if %1 equ %%a (
        goto validprocess
    )
)
echo [31mERROR: PROCESS missing or invalid[0m
echo Usage: ./qrysm.bat PROCESS FLAGS.
echo.
echo PROCESS can be beacon-chain, validator, or client-stats.
echo FLAGS are the flags or arguments passed to the PROCESS.
echo. 
echo Use this script to download the latest Qrysm release binaries.
echo Downloaded binaries are saved to .\dist
echo. 
echo To specify a specific release version:
echo  set USE_QRYSM_VERSION=v1.0.0-alpha3
echo  to resume using the latest release:
echo   set USE_QRYSM_VERSION=
echo.
echo To automatically restart crashed processes:
echo  set QRYSM_AUTORESTART=true^& .\qrysm.bat beacon-chain
echo  to stop autorestart run:
echo   set QRYSM_AUTORESTART=
echo. 
exit /B 1
:validprocess

REM Get full path to qrysm.bat file (excluding filename)
set wrapper_dir=%~dp1dist
reg Query "HKLM\Hardware\Description\System\CentralProcessor\0" | find /i "x86" > NUL && set WinOS=32BIT || set WinOS=64BIT
if %WinOS%==32BIT (
    echo [31mERROR: qrysm is only supported on 64-bit Operating Systems [0m
    exit /b 1
)
if %WinOS%==64BIT (
    set arch=amd64.exe
    set system=windows
)

if not exist "%wrapper_dir%" mkdir "%wrapper_dir%"

REM get_qrysm_version - Find the latest Qrysm version available for download.
:: TODO(now.youtrack.cloud/issue/TQ-1)
REM The release tag (not the release title) names the download assets.
(for /f "tokens=2 delims=:," %%i in ('curl -f -s https://api.github.com/repos/theQRL/qrysm/releases/latest ^| findstr /c:"\"tag_name\""') do set qrysm_version=%%i) || (echo [31mERROR: Starting qrysm requires an internet connection. If you are being blocked by your antivirus, you can download the beacon chain and validator executables from our releases page on Github here https://github.com/theQRL/qrysm/releases/ [0m && exit /b 1)
set qrysm_version=%qrysm_version:"=%
set qrysm_version=%qrysm_version: =%
if not defined qrysm_version (
    echo [31mERROR: Could not determine the latest qrysm release from GitHub. You can pin a version with USE_QRYSM_VERSION.[0m
    exit /b 1
)
echo [37mLatest qrysm release is %qrysm_version%.[0m
IF defined USE_QRYSM_VERSION (
    echo [33mdetected variable USE_QRYSM_VERSION=%USE_QRYSM_VERSION%[0m
    set reason=as specified in USE_QRYSM_VERSION
    set qrysm_version=%USE_QRYSM_VERSION%
) else (
    set reason=automatically selected latest available release
)
echo Using qrysm version %qrysm_version%.

set "asset=%~1-%qrysm_version%-%system%-%arch%"
set "process=%wrapper_dir%\%asset%"
set "url=https://github.com/theQRL/qrysm/releases/download/%qrysm_version%/%asset%"
if exist "%process%" if exist "%process%.sha3-512" if exist "%process%.sig" goto verify

echo Downloading %asset% %reason%
curl -fsSL "%url%.sha3-512" -o "%process%.sha3-512" || exit /b 1
curl -fsSL "%url%.sig" -o "%process%.sig" || exit /b 1
curl -fL "%url%" -o "%process%" || exit /b 1

:verify
echo Checking SHA3-512 integrity. This Windows launcher skips GPG signature verification.
powershell.exe -NoProfile -NonInteractive -Command ^
    "$ErrorActionPreference = 'Stop';" ^
    "$expected = [Text.Encoding]::ASCII.GetString([IO.File]::ReadAllBytes($env:process + '.sha3-512'));" ^
    "$digest = & openssl.exe dgst -sha3-512 -r $env:process;" ^
    "if ($LASTEXITCODE -ne 0) { exit 1 };" ^
    "$actual = ($digest -split ' ', 2)[0];" ^
    "if ($actual -cnotmatch '^[0-9a-f]{128}$' -or -not ($actual + [char]10).Equals($expected)) { exit 1 }"
if errorlevel 1 (
    if not "%QRYSM_ALLOW_UNVERIFIED_BINARIES%"=="1" (
        echo ERROR Failed to verify the SHA3-512 checksum. Check OpenSSL and the downloaded files.
        exit /b 1
    )
    echo WARNING Proceeding with an unverified binary as requested.
)

set processargs=%*
echo Starting Qrysm %processargs%

set "processargs=!processargs:*%1=!" & REM remove process from the list of arguments

:autorestart
    "%process%" %processargs%
    if ERRORLEVEL 1 goto :ERROR
    REM process terminated gracefully
    pause
    exit /b 0

:ERROR
    Echo [91mERROR FAILED[0m
    IF defined QRYSM_AUTORESTART (
        echo QRYSM_autorestart is set, restarting
        GOTO autorestart
    ) else (
        echo an error has occured, set QRYSM_AUTORESTART=1 to automatically restart
    )

:end
REM Variables are set local to this run
EndLocal
