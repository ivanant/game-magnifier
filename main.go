package main

import (
	"math"
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	appTitle  = "游戏放大镜"
	mutexName = "Local\\GameMagnifierSingleInstance"
)

var hInst uintptr

func main() {
	runtime.LockOSThread()

	loadConfig()

	setDPIAware()

	mn := utf16(mutexName)
	m, _, lastErr := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(mn)))
	runtime.KeepAlive(mn)
	if m != 0 {
		if errno, ok := lastErr.(syscall.Errno); ok && errno == ERROR_ALREADY_EXISTS {
			procCloseHandle.Call(m)
			messageBox("游戏放大镜 v"+appVersion+" 已在运行。", appTitle, MB_OK)
			return
		}
	}
	defer func() {
		if m != 0 {
			procCloseHandle.Call(m)
		}
	}()

	hInst, _, _ = procGetModuleHandleW.Call(0)

	screenW = getSystemMetrics(SM_CXSCREEN)
	screenH = getSystemMetrics(SM_CYSCREEN)
	if screenW <= 0 || screenH <= 0 {
		fatal("无法获取屏幕分辨率")
	}
	srcW = int32(math.Floor(float64(screenW) / zoom))
	srcH = int32(math.Floor(float64(screenH) / zoom))
	if srcW < 1 {
		srcW = 1
	}
	if srcH < 1 {
		srcH = 1
	}

	xinputProc = loadXInput()

	createTrayWindow()
	createOverlayWindow()
	initGDI()
	if !gdiReady {
		fatal("初始化 GDI 资源失败")
	}
	if !affinityOK {
		messageBox("当前系统不支持排除自身捕获（需要 Windows 10 2004 及以上版本），\n放大画面可能显示异常。", appTitle, MB_OK|MB_ICONWARNING)
	}

	addTrayIcon()

	r, _, _ := procRegisterHotKey.Call(trayHwnd, hotkeyID, MOD_CONTROL|MOD_ALT|MOD_NOREPEAT, VK_Z)
	if r == 0 {
		messageBox("注册全局热键 Ctrl+Alt+Z 失败，可能已被其他程序占用。\n仍可通过托盘图标菜单开关放大镜。", appTitle, MB_OK|MB_ICONWARNING)
	}

	runMessageLoop()

	cleanup()
}

func setDPIAware() {
	r, _, _ := procSetProcessDpiAwarenessContext.Call(^uintptr(3))
	if r == 0 {
		procSetProcessDPIAware.Call()
	}
}

func runMessageLoop() {
	var msg MSG
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		runtime.KeepAlive(&msg)
		if int32(r) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
		runtime.KeepAlive(&msg)
	}
}

func cleanup() {
	removeTrayIcon()
	if overlayHwnd != 0 {
		procKillTimer.Call(overlayHwnd, timerID)
		procShowWindow.Call(overlayHwnd, SW_HIDE)
	}
	cleanupGDI()
}

func quitApp() {
	procPostQuitMessage.Call(0)
}

func utf16(s string) *uint16 {
	p, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		p, _ = syscall.UTF16PtrFromString("?")
	}
	return p
}

func messageBox(text, caption string, flags uint32) {
	t := utf16(text)
	c := utf16(caption)
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), uintptr(flags))
	runtime.KeepAlive(t)
	runtime.KeepAlive(c)
}

func fatal(msg string) {
	messageBox(msg, appTitle, MB_OK|MB_ICONERROR)
	os.Exit(1)
}
