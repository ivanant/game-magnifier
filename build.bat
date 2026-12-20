@echo off
setlocal
cd /d "%~dp0"

if not exist dist mkdir dist

echo [1/3] Generating icon.ico from icon.svg ...
go run ./tools/icon || goto :fail

echo [2/3] Embedding icon resource (rsrc.syso) ...
go tool rsrc -ico icon.ico -o rsrc.syso || goto :fail

echo [3/3] Building dist\game-magnifier.exe ...
go build -trimpath -ldflags="-H=windowsgui" -o dist\game-magnifier.exe . || goto :fail

copy /Y config.json dist\config.json >nul

echo.
echo Build succeeded: %~dp0dist\game-magnifier.exe
exit /b 0

:fail
echo.
echo Build failed.
exit /b 1
