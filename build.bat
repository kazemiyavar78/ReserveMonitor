@echo off
setlocal
cd /d "%~dp0"

set GOOS=windows
set GOARCH=386
set CGO_ENABLED=0

go build -trimpath -o ReserveMonitor.exe .
if errorlevel 1 (
  echo Build failed.
  exit /b 1
)

echo Built ReserveMonitor.exe ^(windows/386^)
