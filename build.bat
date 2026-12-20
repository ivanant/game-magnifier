@echo off
setlocal
cd /d "%~dp0"

if not exist dist mkdir dist

set "NEED_ICO=0"
set "NEED_SYSO=0"
call :is_newer icon.svg icon.ico || set "NEED_ICO=1"
call :is_newer tools\icon\main.go icon.ico || set "NEED_ICO=1"
set "NEED_SYSO=%NEED_ICO%"
call :is_newer icon.ico rsrc.syso || set "NEED_SYSO=1"

if "%NEED_ICO%"=="1" (
  echo [1/3] Generating icon.ico from icon.svg ...
  go run ./tools/icon || goto :fail
) else (
  echo [1/3] icon.ico is up to date, skipping.
)

if "%NEED_SYSO%"=="1" (
  echo [2/3] Embedding icon resource ^(rsrc.syso^) ...
  go tool rsrc -ico icon.ico -o rsrc.syso || goto :fail
) else (
  echo [2/3] rsrc.syso is up to date, skipping.
)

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

:is_newer
rem Returns exit code 1 when %~1 is newer than %~2, or %~2 does not exist.
if not exist "%~2" exit /b 1
powershell -NoProfile -Command "if ((Get-Item -LiteralPath '%~1').LastWriteTimeUtc -gt (Get-Item -LiteralPath '%~2').LastWriteTimeUtc) { exit 1 } else { exit 0 }"
exit /b %errorlevel%
