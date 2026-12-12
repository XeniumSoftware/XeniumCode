@echo off
setlocal
cd /d "%~dp0"
where go >nul 2>nul
if errorlevel 1 (
    echo Go was not found. Install Go 1.23 or later and reopen this terminal.
    exit /b 1
)
set "ISCC="
for /f "delims=" %%I in ('where ISCC.exe 2^>nul') do if not defined ISCC set "ISCC=%%I"
if not defined ISCC if exist "%ProgramFiles(x86)%\Inno Setup 6\ISCC.exe" set "ISCC=%ProgramFiles(x86)%\Inno Setup 6\ISCC.exe"
if not defined ISCC if exist "%ProgramFiles%\Inno Setup 6\ISCC.exe" set "ISCC=%ProgramFiles%\Inno Setup 6\ISCC.exe"
if not defined ISCC (
    echo Inno Setup 6 was not found. Install it or add ISCC.exe to PATH.
    exit /b 1
)
if not exist dist mkdir dist
echo Building Xenium Code for Windows...
set GOOS=windows
set GOARCH=amd64
go build -trimpath -ldflags="-s -w" -o dist\XeniumCode.exe .
if errorlevel 1 exit /b 1
copy /Y dist\XeniumCode.exe dist\xenium.exe >nul
if errorlevel 1 exit /b 1
echo Building the Xenium Code installer...
"%ISCC%" /DAppVersion=0.1.0 installer\XeniumCode.iss
if errorlevel 1 exit /b 1
echo.
echo Build complete:
echo   dist\XeniumCode.exe
echo   dist\xenium.exe
echo   dist\XeniumCode-Setup.exe
