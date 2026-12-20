package main

import (
	"runtime"
	"syscall"
	"unsafe"
)

var (
	trayWndProcCB = syscall.NewCallback(trayWndProc)
	trayHwnd      uintptr
	trayNID       NOTIFYICONDATAW
)

const trayClassName = "GameMagnifierTrayClass"

func createTrayWindow() {
	className := utf16(trayClassName)
	wc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		LpfnWndProc:   trayWndProcCB,
		HInstance:     hInst,
		LpszClassName: className,
	}
	atom, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	runtime.KeepAlive(&wc)
	if atom == 0 {
		fatal("注册托盘窗口类失败: " + err.Error())
	}
	title := utf16("GameMagnifierTray")
	hwnd, _, err := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		0,
		0, 0, 0, 0,
		0, 0,
		hInst,
		0,
	)
	runtime.KeepAlive(className)
	runtime.KeepAlive(title)
	if hwnd == 0 {
		fatal("创建托盘窗口失败: " + err.Error())
	}
	trayHwnd = hwnd
}

func addTrayIcon() {
	icon, _, _ := procLoadIconW.Call(0, IDI_APPLICATION)
	trayNID = NOTIFYICONDATAW{
		CbSize:           uint32(unsafe.Sizeof(NOTIFYICONDATAW{})),
		HWnd:             trayHwnd,
		UID:              1,
		UFlags:           NIF_MESSAGE | NIF_ICON | NIF_TIP,
		UCallbackMessage: appWM,
		HIcon:            icon,
	}
	tip := syscall.StringToUTF16("游戏放大镜 (Ctrl+Alt+Z)")
	copy(trayNID.SzTip[:], tip)
	r, _, _ := procShellNotifyIconW.Call(NIM_ADD, uintptr(unsafe.Pointer(&trayNID)))
	runtime.KeepAlive(&trayNID)
	if r == 0 {
		fatal("无法创建系统托盘图标")
	}
}

func removeTrayIcon() {
	if trayHwnd == 0 {
		return
	}
	procShellNotifyIconW.Call(NIM_DELETE, uintptr(unsafe.Pointer(&trayNID)))
	runtime.KeepAlive(&trayNID)
}

func trayWndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	switch msg {
	case appWM:
		switch lparam & 0xFFFF {
		case WM_LBUTTONUP, WM_RBUTTONUP:
			showTrayMenu(hwnd)
		}
		return 0
	case WM_HOTKEY:
		if int(wparam) == hotkeyID {
			toggleMagnifier()
		}
		return 0
	case WM_COMMAND:
		handleCommand(int(wparam & 0xFFFF))
		return 0
	case WM_DESTROY:
		quitApp()
		return 0
	}
	return defWindowProc(hwnd, msg, wparam, lparam)
}

func handleCommand(cmd int) {
	switch cmd {
	case cmdToggle:
		toggleMagnifier()
	case cmdExit:
		quitApp()
	}
}

func showTrayMenu(hwnd uintptr) {
	menu, _, _ := procCreatePopupMenu.Call()
	flags := uint32(MF_STRING)
	if overlayActive {
		flags |= MF_CHECKED
	}
	appendMenu(menu, flags, cmdToggle, "放大镜 (Ctrl+Alt+Z)")
	appendMenu(menu, MF_STRING, cmdExit, "退出")

	var pt POINT
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	runtime.KeepAlive(&pt)

	procSetForegroundWindow.Call(hwnd)
	cmd, _, _ := procTrackPopupMenu.Call(menu, TPM_RIGHTBUTTON|TPM_BOTTOMALIGN|TPM_RETURNCMD, uintptr(pt.X), uintptr(pt.Y), 0, hwnd, 0)
	procDestroyMenu.Call(menu)
	procPostMessageW.Call(hwnd, WM_NULL, 0, 0)

	if cmd != 0 {
		handleCommand(int(cmd))
	}
}

func appendMenu(menu uintptr, flags uint32, id uintptr, text string) {
	t := utf16(text)
	procAppendMenuW.Call(menu, uintptr(flags), id, uintptr(unsafe.Pointer(t)))
	runtime.KeepAlive(t)
}
