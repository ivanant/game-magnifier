package main

import (
	"math"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

const zoom = 2.0

// 鼠标/触摸拖动时视野中心的平移比例：指针移动 1 像素，视野中心移动
// cursorPanScale 像素。旧版是 1/zoom (0.5)，从屏幕中心一次拖到边缘只能移动
// 半个视野；1.0 时一次从中心拖到边缘即可把画面移到角落。
const cursorPanScale = 1.0

// 帧定时器间隔（毫秒）。16ms 对应约 60fps；Windows 默认时钟精度 15.6ms，
// 实际约 64Hz。放大是 GDI 拉伸，CPU 忙不过来时 WM_TIMER 会自动合并，不会堆积。
const frameTimerMS = 16

var (
	overlayWndProcCB = syscall.NewCallback(overlayWndProc)
	overlayHwnd      uintptr
	overlayActive    bool
	screenW, screenH int32
	srcW, srcH       int32
	viewCX, viewCY   float64
	screenDC         uintptr
	overlayDC        uintptr
	memDC            uintptr
	memBmp           uintptr
	oldBmp           uintptr
	gdiReady         bool
	lastTick         time.Time
	lastCursor       POINT
	hasLastCursor    bool
	affinityOK       bool
	xinputProc       *syscall.Proc
	tickCount        uint64
)

func createOverlayWindow() {
	className := utf16("GameMagnifierOverlayClass")
	wc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		LpfnWndProc:   overlayWndProcCB,
		HInstance:     hInst,
		LpszClassName: className,
	}
	atom, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	runtime.KeepAlive(&wc)
	if atom == 0 {
		fatal("注册覆盖窗口类失败: " + err.Error())
	}
	title := utf16("GameMagnifierOverlay")
	exStyle := uint32(WS_EX_TOPMOST | WS_EX_TRANSPARENT | WS_EX_NOACTIVATE | WS_EX_TOOLWINDOW)
	hwnd, _, err := procCreateWindowExW.Call(
		uintptr(exStyle),
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		uintptr(WS_POPUP),
		0, 0, uintptr(screenW), uintptr(screenH),
		0, 0, hInst, 0,
	)
	runtime.KeepAlive(className)
	runtime.KeepAlive(title)
	if hwnd == 0 {
		fatal("创建覆盖窗口失败: " + err.Error())
	}
	overlayHwnd = hwnd

	r, _, _ := procSetWindowDisplayAffinity.Call(hwnd, WDA_EXCLUDEFROMCAPTURE)
	affinityOK = r != 0
}

func initGDI() {
	screenDC, _, _ = procGetDC.Call(0)
	overlayDC, _, _ = procGetDC.Call(overlayHwnd)
	memDC, _, _ = procCreateCompatibleDC.Call(screenDC)
	memBmp, _, _ = procCreateCompatibleBitmap.Call(screenDC, uintptr(srcW), uintptr(srcH))
	if memDC != 0 && memBmp != 0 {
		oldBmp, _, _ = procSelectObject.Call(memDC, memBmp)
	}
	gdiReady = screenDC != 0 && overlayDC != 0 && memDC != 0 && memBmp != 0
}

func cleanupGDI() {
	if !gdiReady {
		return
	}
	gdiReady = false
	if memDC != 0 {
		if oldBmp != 0 {
			procSelectObject.Call(memDC, oldBmp)
		}
		if memBmp != 0 {
			procDeleteObject.Call(memBmp)
		}
		procDeleteDC.Call(memDC)
	}
	if screenDC != 0 {
		procReleaseDC.Call(0, screenDC)
	}
	if overlayDC != 0 && overlayHwnd != 0 {
		procReleaseDC.Call(overlayHwnd, overlayDC)
	}
	screenDC, overlayDC, memDC, memBmp, oldBmp = 0, 0, 0, 0, 0
}

func overlayWndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	switch msg {
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		var ps PAINTSTRUCT
		hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		runtime.KeepAlive(&ps)
		if overlayActive && hdc != 0 {
			renderToDC(hdc)
		}
		procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		runtime.KeepAlive(&ps)
		return 0
	case WM_TIMER:
		if overlayActive && wparam == timerID {
			onTick()
		}
		return 0
	case WM_CLOSE:
		return 0
	}
	return defWindowProc(hwnd, msg, wparam, lparam)
}

func onTick() {
	now := time.Now()
	dt := now.Sub(lastTick).Seconds()
	lastTick = now
	if dt < 0 {
		dt = 0
	}
	if dt > 0.1 {
		dt = 0.1
	}

	if xinputProc != nil {
		var st XINPUT_STATE
		r, _, _ := xinputProc.Call(0, uintptr(unsafe.Pointer(&st)))
		runtime.KeepAlive(&st)
		if r == 0 {
			lx := float64(st.Gamepad.ThumbLX)
			ly := float64(st.Gamepad.ThumbLY)
			mag := math.Hypot(lx, ly)
			const deadzone = 7849.0
			if mag > deadzone {
				strength := (mag - deadzone) / (32767.0 - deadzone)
				if strength > 1 {
					strength = 1
				}
				dx := (lx / mag) * strength
				dy := (ly / mag) * strength
				viewCX += dx * float64(srcW) * 0.9 * dt
				viewCY -= dy * float64(srcH) * 0.9 * dt
			}
		}
	}

	var pt POINT
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	runtime.KeepAlive(&pt)
	if hasLastCursor {
		dx := float64(pt.X - lastCursor.X)
		dy := float64(pt.Y - lastCursor.Y)
		viewCX += dx * cursorPanScale
		viewCY += dy * cursorPanScale
		lastCursor = pt
	} else {
		lastCursor = pt
		hasLastCursor = true
	}

	clampView()
	renderToDC(overlayDC)

	tickCount++
	if tickCount%30 == 0 {
		procSetWindowPos.Call(overlayHwnd, hwndTopmost, 0, 0, 0, 0, SWP_NOMOVE|SWP_NOSIZE|SWP_NOACTIVATE|SWP_NOOWNERZORDER)
	}
}

func clampView() {
	halfW := float64(srcW) / 2
	halfH := float64(srcH) / 2
	if viewCX < halfW {
		viewCX = halfW
	}
	if viewCX > float64(screenW)-halfW {
		viewCX = float64(screenW) - halfW
	}
	if viewCY < halfH {
		viewCY = halfH
	}
	if viewCY > float64(screenH)-halfH {
		viewCY = float64(screenH) - halfH
	}
}

func renderToDC(hdc uintptr) {
	if !gdiReady {
		return
	}
	srcX := int(math.Round(viewCX - float64(srcW)/2))
	srcY := int(math.Round(viewCY - float64(srcH)/2))
	if srcX < 0 {
		srcX = 0
	}
	if srcY < 0 {
		srcY = 0
	}
	if srcX > int(screenW-srcW) {
		srcX = int(screenW - srcW)
	}
	if srcY > int(screenH-srcH) {
		srcY = int(screenH - srcH)
	}

	procBitBlt.Call(memDC, 0, 0, uintptr(srcW), uintptr(srcH), screenDC, uintptr(srcX), uintptr(srcY), SRCCOPY)
	procSetStretchBltMode.Call(hdc, HALFTONE)
	procSetBrushOrgEx.Call(hdc, 0, 0, 0)
	procStretchBlt.Call(hdc, 0, 0, uintptr(screenW), uintptr(screenH), memDC, 0, 0, uintptr(srcW), uintptr(srcH), SRCCOPY)
}

func toggleMagnifier() {
	if !overlayActive {
		overlayActive = true
		viewCX = float64(screenW) / 2
		viewCY = float64(screenH) / 2
		var pt POINT
		procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
		runtime.KeepAlive(&pt)
		lastCursor = pt
		hasLastCursor = true
		lastTick = time.Now()
		clampView()
		procSetWindowPos.Call(overlayHwnd, hwndTopmost, 0, 0, uintptr(screenW), uintptr(screenH), SWP_NOACTIVATE|SWP_SHOWWINDOW)
		procShowWindow.Call(overlayHwnd, SW_SHOW)
		procSetTimer.Call(overlayHwnd, timerID, frameTimerMS, 0)
		renderToDC(overlayDC)
	} else {
		overlayActive = false
		procKillTimer.Call(overlayHwnd, timerID)
		procShowWindow.Call(overlayHwnd, SW_HIDE)
		procInvalidateRect.Call(overlayHwnd, 0, 0)
	}
}
