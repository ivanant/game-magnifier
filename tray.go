package main

import (
	_ "embed"
	"encoding/binary"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	trayWndProcCB = syscall.NewCallback(trayWndProc)
	trayHwnd      uintptr
	trayNID       NOTIFYICONDATAW
)

//go:embed icon.ico
var iconICO []byte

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
	icon := trayIcon()
	trayNID = NOTIFYICONDATAW{
		CbSize:           uint32(unsafe.Sizeof(NOTIFYICONDATAW{})),
		HWnd:             trayHwnd,
		UID:              1,
		UFlags:           NIF_MESSAGE | NIF_ICON | NIF_TIP,
		UCallbackMessage: appWM,
		HIcon:            icon,
	}
	tip := syscall.StringToUTF16(fmt.Sprintf("游戏放大镜 v%s (Ctrl+Alt+Z)", appVersion))
	copy(trayNID.SzTip[:], tip)
	r, _, _ := procShellNotifyIconW.Call(NIM_ADD, uintptr(unsafe.Pointer(&trayNID)))
	runtime.KeepAlive(&trayNID)
	if r == 0 {
		fatal("无法创建系统托盘图标")
	}
}

// trayIcon builds a small icon from the embedded multi-size icon.ico, choosing
// the entry closest to the system small-icon size. It falls back to the stock
// application icon if the embedded data cannot be used.
func trayIcon() uintptr {
	if len(iconICO) >= 6 {
		count := int(binary.LittleEndian.Uint16(iconICO[4:6]))
		target := int(getSystemMetrics(SM_CXSMICON))
		if target <= 0 {
			target = 16
		}
		best := -1
		bestScore := int(^uint(0) >> 1)
		for i := 0; i < count; i++ {
			off := 6 + i*16
			if off+16 > len(iconICO) {
				break
			}
			e := iconICO[off : off+16]
			w := int(e[0])
			if w == 0 {
				w = 256
			}
			size := int(binary.LittleEndian.Uint32(e[8:12]))
			dataOff := int(binary.LittleEndian.Uint32(e[12:16]))
			if size == 0 || dataOff < 0 || dataOff+size > len(iconICO) {
				continue
			}
			score := w - target
			if score < 0 {
				score = -score + 10000 // prefer entries at least as large as target
			}
			if score < bestScore {
				bestScore = score
				best = i
			}
		}
		if best >= 0 {
			e := iconICO[6+best*16 : 6+best*16+16]
			w := int(e[0])
			if w == 0 {
				w = 256
			}
			h := int(e[1])
			if h == 0 {
				h = 256
			}
			size := int(binary.LittleEndian.Uint32(e[8:12]))
			dataOff := int(binary.LittleEndian.Uint32(e[12:16]))
			ptr := uintptr(unsafe.Pointer(&iconICO[dataOff]))
			hicon, _, _ := procCreateIconFromResourceEx.Call(ptr, uintptr(size), 1, 0x00030000, uintptr(w), uintptr(h), 0)
			runtime.KeepAlive(iconICO)
			if hicon != 0 {
				return hicon
			}
		}
	}
	icon, _, _ := procLoadIconW.Call(0, IDI_APPLICATION)
	return icon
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
	case cmdAbout:
		messageBox("游戏放大镜\n版本：v"+appVersion, appTitle+" v"+appVersion, MB_OK)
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
	appendMenu(menu, MF_STRING, cmdAbout, "软件信息 (v"+appVersion+")")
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
