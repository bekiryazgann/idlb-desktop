//go:build windows

package gui

import (
	"sync"
	"syscall"
	"unsafe"

	"github.com/lxn/win"
	"golang.org/x/sys/windows"
)

// --------- Content arayüzleri ---------

type Content interface {
	Init(parent win.HWND)
	HandleCommand(wParam, lParam uintptr) bool
	OnShow()
	OnHide()
	Dispose()
	OnResize(width, height int32)
}

// İsteğe bağlı: WM_PAINT delegasyonu
type Painter interface {
	Paint(hdc win.HDC, rc win.RECT)
}

var (
	initOnce  sync.Once
	hInstance win.HINSTANCE
	classAtom win.ATOM
	hwnd      win.HWND
	isVisible bool

	popupW int32 = 340
	popupH int32 = 360

	className  = syscallString("IDLBPopupClass")
	windowName = syscallString("IDLB Popup")

	activeContent Content
)

// ---------- Helpers ----------

func syscallString(s string) *uint16 {
	u, _ := windows.UTF16PtrFromString(s)
	return u
}

func SetContent(c Content) {
	activeContent = c
	if hwnd != 0 && activeContent != nil {
		activeContent.Init(hwnd)
		activeContent.OnResize(popupW, popupH)
	}
}

func SetSize(w, h int32) {
	popupW, popupH = w, h
	if hwnd != 0 {
		win.SetWindowPos(hwnd, 0, 0, 0, popupW, popupH,
			win.SWP_NOMOVE|win.SWP_NOZORDER|win.SWP_NOACTIVATE)
		if activeContent != nil {
			activeContent.OnResize(popupW, popupH)
		}
		applyRoundedCorners(hwnd, 10)
	}
}

// --- interop: user32/gdi32 (rounded region) ---
var (
	modUser32              = windows.NewLazySystemDLL("user32.dll")
	modGdi32               = windows.NewLazySystemDLL("gdi32.dll")
	procCreateRoundRectRgn = modGdi32.NewProc("CreateRoundRectRgn")
	procSetWindowRgn       = modUser32.NewProc("SetWindowRgn")
)

func createRoundRectRgn(left, top, right, bottom, width, height int32) win.HRGN {
	r, _, _ := procCreateRoundRectRgn.Call(
		uintptr(left), uintptr(top),
		uintptr(right), uintptr(bottom),
		uintptr(width), uintptr(height),
	)
	return win.HRGN(r)
}

func setWindowRgn(h win.HWND, rgn win.HRGN, redraw bool) bool {
	var rd uintptr
	if redraw {
		rd = 1
	}
	ret, _, _ := procSetWindowRgn.Call(uintptr(h), uintptr(rgn), rd)
	return ret != 0
}

// Win11 DWM corner + Region
func applyRoundedCorners(h win.HWND, radius int32) {
	const (
		DWMWA_WINDOW_CORNER_PREFERENCE = 33
		DWMWCP_ROUND                   = 2
	)
	if dwmapi := windows.NewLazySystemDLL("dwmapi.dll"); dwmapi.Load() == nil {
		if proc := dwmapi.NewProc("DwmSetWindowAttribute"); proc.Find() == nil {
			pref := uintptr(DWMWCP_ROUND)
			proc.Call(
				uintptr(h),
				uintptr(DWMWA_WINDOW_CORNER_PREFERENCE),
				uintptr(unsafe.Pointer(&pref)),
				unsafe.Sizeof(pref),
			)
		}
	}
	hrgn := createRoundRectRgn(0, 0, popupW, popupH, radius*2, radius*2)
	setWindowRgn(h, hrgn, true)
}

// --------- Pencere oluşturma ---------

func ensureWindow() {
	initOnce.Do(func() {
		hInstance = win.GetModuleHandle(nil)

		var wc win.WNDCLASSEX
		wc.CbSize = uint32(unsafe.Sizeof(wc))
		wc.Style = win.CS_HREDRAW | win.CS_VREDRAW
		wc.LpfnWndProc = syscall.NewCallback(wndProc)
		wc.HInstance = hInstance
		wc.HCursor = win.LoadCursor(0, (*uint16)(unsafe.Pointer(uintptr(win.IDC_ARROW))))
		wc.HbrBackground = win.HBRUSH(win.COLOR_WINDOW + 1)
		wc.LpszClassName = className

		classAtom = win.RegisterClassEx(&wc)

		exStyle := uint32(win.WS_EX_TOOLWINDOW | win.WS_EX_TOPMOST)
		style := uint32(win.WS_POPUP)

		hwnd = win.CreateWindowEx(
			exStyle,
			className,
			windowName,
			style,
			0, 0, popupW, popupH,
			0, 0, hInstance, nil,
		)

		styleNew := win.GetWindowLong(hwnd, win.GWL_STYLE)
		styleNew &^= (win.WS_CAPTION | win.WS_THICKFRAME | win.WS_MAXIMIZEBOX | win.WS_MINIMIZEBOX | win.WS_SYSMENU)
		win.SetWindowLong(hwnd, win.GWL_STYLE, styleNew)

		applyRoundedCorners(hwnd, 10)

		if activeContent != nil {
			activeContent.Init(hwnd)
			activeContent.OnResize(popupW, popupH)
		}

		win.ShowWindow(hwnd, win.SW_HIDE)
	})
}

// Dış API — tray tıkında çağır
func OpenWindow() {
	ensureWindow()
	if isVisible {
		HideWindow()
		return
	}
	var pt win.POINT
	win.GetCursorPos(&pt)
	x := pt.X - popupW/2
	y := pt.Y - popupH - 8
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}

	trayHwnd := win.FindWindow(syscallString("Shell_TrayWnd"), nil)
	if trayHwnd != 0 {
		win.SetWindowPos(hwnd, trayHwnd, x, y, popupW, popupH,
			win.SWP_NOACTIVATE|win.SWP_SHOWWINDOW)
	}
	// hemen ardından tekrar TOPMOST'a al (bazı sistemlerde tray'den sonra kayabilir)
	win.SetWindowPos(hwnd, win.HWND_TOPMOST, x, y, popupW, popupH,
		win.SWP_NOACTIVATE|win.SWP_SHOWWINDOW)

	isVisible = true
	if activeContent != nil {
		activeContent.OnShow()
	}
	win.UpdateWindow(hwnd)
}

func HideWindow() {
	if hwnd == 0 {
		return
	}
	win.ShowWindow(hwnd, win.SW_HIDE)
	isVisible = false
	if activeContent != nil {
		activeContent.OnHide()
	}
}

// --------- WndProc ---------

func wndProc(h win.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case win.WM_ACTIVATE:
		if win.LOWORD(uint32(wParam)) == win.WA_INACTIVE && isVisible {
			HideWindow()
		}

	case win.WM_SIZE:
		if activeContent != nil {
			w := int32(win.LOWORD(uint32(lParam)))
			hh := int32(win.HIWORD(uint32(lParam)))
			activeContent.OnResize(w, hh)
		}

	case win.WM_COMMAND:
		if activeContent != nil && activeContent.HandleCommand(wParam, lParam) {
			return 0
		}

	case win.WM_PAINT:
		if p, ok := activeContent.(Painter); ok {
			var ps win.PAINTSTRUCT
			hdc := win.BeginPaint(h, &ps)
			var rc win.RECT
			win.GetClientRect(h, &rc)
			p.Paint(hdc, rc)
			win.EndPaint(h, &ps)
			return 0
		}

	case win.WM_KEYDOWN:
		if wParam == win.VK_ESCAPE {
			HideWindow()
			return 0
		}

	case win.WM_NCHITTEST:
		return win.HTCLIENT

	case win.WM_DESTROY:
		isVisible = false
		if activeContent != nil {
			activeContent.Dispose()
		}
	}
	return win.DefWindowProc(h, msg, wParam, lParam)
}
