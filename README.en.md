[中文](README.md) | **English**

# Game Magnifier

A full-screen screen magnifier built for games on Windows: press one hotkey and the whole screen is magnified 2× across your display, with the view panning along with your mouse or controller stick. A single native executable that never modifies or injects into the game.

## What makes it special for full-screen games

- **The magnified view never captures itself.** The overlay window is excluded from screen capture via `SetWindowDisplayAffinity(WDA_EXCLUDEFROMCAPTURE)`, so the magnifier always samples the real game underneath instead of creating an infinite hall-of-mirrors effect.
- **Truly on top of full-screen games, without stealing input.** The overlay is a borderless, topmost, click-through, non-activating, tool-window overlay (`WS_EX_TOPMOST | WS_EX_TRANSPARENT | WS_EX_NOACTIVATE | WS_EX_TOOLWINDOW`). It re-asserts topmost about twice a second, never pushes the game to the background, and lets clicks and key presses pass straight through to the game.
- **Zero injection, zero hooks.** It only uses native Windows GDI to grab the screen (`BitBlt`) and stretch it (`StretchBlt`). No DLL is injected into the game, no game files are touched, and no DirectX hook is needed, so the game itself is never modified.
- **Look where you point — mouse or controller.** When enabled, the view starts at the screen center. Moving the mouse pans the view 1:1, so one drag from center to the screen edge reaches the corner; the left stick of an Xbox controller pans too (with a dead zone, about 0.9 screen per second). The view is clamped to the screen bounds.
- **Native and lightweight.** Pure Go talking to Win32 APIs — no Electron, no runtime dependencies, a single `game-magnifier.exe`. A 16 ms timer refreshes at roughly 60 fps, and frames coalesce automatically when GDI falls behind, so no latency ever piles up.

## Features

- 2× full-screen magnification (`zoom = 2.0`).
- Global hotkey `Ctrl+Alt+Z` toggles the magnifier.
- System tray icon: right-click menu to toggle the magnifier, view version, or exit.
- Single-instance: launching again shows an “already running” message.
- High-DPI aware (Per-Monitor V2, with fallback to system DPI awareness).
- The version number is embedded from `config.json` at build time.

## Usage

### Option 1: Download a GitHub Release

1. Go to the Releases page of the GitHub repository and download the latest version (extract the archive if one is provided).
2. Run `game-magnifier.exe`; the app stays in the system tray.
3. Start your game and press `Ctrl+Alt+Z` to toggle the magnifier on or off.
4. Move the mouse or push the left controller stick to pan the magnified area.
5. The tray menu offers “Magnifier / About / Exit” for toggling, version info, and quitting.

### Option 2: Build from source and run

1. Install Go (the version declared in [go.mod](go.mod) applies).
2. Run `build.bat` in the project root; it produces `dist\game-magnifier.exe`.
3. Run `dist\game-magnifier.exe`; toggling the magnifier and panning the view work the same as in Option 1.

## Requirements

- Windows 10 version 2004 or later (older versions lack self-capture exclusion; the app warns at startup and the image may be wrong).
- Mouse for panning; controller panning needs XInput (`xinput1_4.dll` / `xinput1_3.dll` / `xinput9_1_0.dll`).

## Build

```bat
build.bat
```

The build script generates `icon.ico` from `icon.svg`, embeds the icon resource with `go tool rsrc`, and builds `dist\game-magnifier.exe`.
