//go:build windows

package gui

import (
	"unsafe"

	"github.com/lxn/win"
	"golang.org/x/sys/windows"
)

// --------- GDI yardımcıları ---------

const (
	_STOCK_SYSTEM_FONT      = 13
	_STOCK_DEFAULT_GUI_FONT = 17
)

type LOGFONTW struct {
	Height         int32
	Width          int32
	Escapement     int32
	Orientation    int32
	Weight         int32
	Italic         byte
	Underline      byte
	StrikeOut      byte
	CharSet        byte
	OutPrecision   byte
	ClipPrecision  byte
	Quality        byte
	PitchAndFamily byte
	FaceName       [32]uint16
}

var (
	gdi32                   = windows.NewLazySystemDLL("gdi32.dll")
	user32                  = windows.NewLazySystemDLL("user32.dll")
	procCreateFontIndirectW = gdi32.NewProc("CreateFontIndirectW")
	procDeleteObject        = gdi32.NewProc("DeleteObject")
	procCreateSolidBrush    = gdi32.NewProc("CreateSolidBrush")
	procSelectObject        = gdi32.NewProc("SelectObject")
	procSetTextColor        = gdi32.NewProc("SetTextColor")
	procSetBkMode           = gdi32.NewProc("SetBkMode")
	procDrawTextW           = user32.NewProc("DrawTextW")
	modUser32_SW            = windows.NewLazySystemDLL("user32.dll")
	procSetWindowTextW      = modUser32_SW.NewProc("SetWindowTextW")
	procFillRgn             = gdi32.NewProc("FillRgn")
	procFrameRgn            = gdi32.NewProc("FrameRgn")
	procFillRect            = user32.NewProc("FillRect")
)

func fillRect(hdc win.HDC, rc *win.RECT, brush win.HBRUSH) {
	procFillRect.Call(
		uintptr(hdc),
		uintptr(unsafe.Pointer(rc)),
		uintptr(brush),
	)
}

func setWindowText(h win.HWND, s string) bool {
	if h == 0 {
		return false
	}
	p := syscallString(s)
	r, _, _ := procSetWindowTextW.Call(uintptr(h), uintptr(unsafe.Pointer(p)))
	return r != 0
}

func createFont(face string, heightPx int32, weight int32) win.HFONT {
	var lf LOGFONTW
	lf.Height = -heightPx // 96dpi varsayımıyla px ~ pt
	lf.Weight = weight
	copy(lf.FaceName[:], windows.StringToUTF16(face))
	h, _, _ := procCreateFontIndirectW.Call(uintptr(unsafe.Pointer(&lf)))
	return win.HFONT(h)
}

func setFont(hdc win.HDC, f win.HFONT) win.HGDIOBJ {
	old, _, _ := procSelectObject.Call(uintptr(hdc), uintptr(f))
	return win.HGDIOBJ(old)
}

func setTextColor(hdc win.HDC, rgb uint32) {
	procSetTextColor.Call(uintptr(hdc), uintptr(rgb))
}

func setBkMode(hdc win.HDC, mode int32) {
	procSetBkMode.Call(uintptr(hdc), uintptr(mode)) // 1=OPAQUE, 2=TRANSPARENT
}

func drawText(hdc win.HDC, text string, rc *win.RECT, format uint32) {
	w := syscallString(text)
	procDrawTextW.Call(
		uintptr(hdc),
		uintptr(unsafe.Pointer(w)),
		uintptr(len(text)),
		uintptr(unsafe.Pointer(rc)),
		uintptr(format),
	)
}

func createBrush(rgb uint32) win.HBRUSH {
	h, _, _ := procCreateSolidBrush.Call(uintptr(rgb))
	return win.HBRUSH(h)
}

func fillRoundedRect(hdc win.HDC, rc win.RECT, radius int32, brush win.HBRUSH, penColorRGB uint32) {
	// region
	rgn, _, _ := procCreateRoundRectRgn.Call(
		uintptr(rc.Left), uintptr(rc.Top),
		uintptr(rc.Right), uintptr(rc.Bottom),
		uintptr(radius*2), uintptr(radius*2),
	)
	// fill
	procFillRgn.Call(uintptr(hdc), rgn, uintptr(brush))
	// frame (ince kenar)
	borderBrush := createBrush(penColorRGB)
	procFrameRgn.Call(uintptr(hdc), rgn, uintptr(borderBrush), 1, 1)
	procDeleteObject.Call(uintptr(borderBrush))
	procDeleteObject.Call(rgn)
}

// --------- İçerik veri modeli ---------

type LicenseData struct {
	StatusText      string // "Geçerli"
	ExpireDate      string // "23.10.2026"
	RemainingDays   string // "361"
	Software        string // "team-viewer-test"
	Duration        string // "one"
	UserName        string // "Halil Sezai"
	Company         string // "Sezai İNŞ SAN TİC LTD ŞTİ"
	Contact         string // "+90 556 722 56 77"
	Provider        string // "İstanbul Diagnostic"
	ProviderContact string // "+90 551 722 56 77"
}

type LicenseContent struct {
	// Statics (değerleri kolay güncellemek için)
	hParent win.HWND

	lblSoftware win.HWND
	valSoftware win.HWND
	lblDuration win.HWND
	valDuration win.HWND
	lblUser     win.HWND
	valUser     win.HWND
	lblCompany  win.HWND
	valCompany  win.HWND
	lblContact  win.HWND
	valContact  win.HWND
	lblProvider win.HWND
	valProvider win.HWND
	lblPContact win.HWND
	valPContact win.HWND

	// Fontlar
	fontTitle   win.HFONT // 13px semibold
	fontCardBig win.HFONT // 16px semibold
	fontLabel   win.HFONT // 9px regular
	fontValue   win.HFONT // 11px semibold

	data LicenseData
}

// ---- API ----

func NewLicenseContent(d LicenseData) *LicenseContent {
	return &LicenseContent{data: d}
}

func (c *LicenseContent) SetData(d LicenseData) {
	c.data = d
	// statik değerleri güncelle
	if c.valSoftware != 0 {
		setWindowText(c.valSoftware, d.Software)
	}
	if c.valDuration != 0 {
		setWindowText(c.valDuration, d.Duration)
	}
	if c.valUser != 0 {
		setWindowText(c.valUser, d.UserName)
	}
	if c.valCompany != 0 {
		setWindowText(c.valCompany, d.Company)
	}
	if c.valContact != 0 {
		setWindowText(c.valContact, d.Contact)
	}
	if c.valProvider != 0 {
		setWindowText(c.valProvider, d.Provider)
	}
	if c.valPContact != 0 {
		setWindowText(c.valPContact, d.ProviderContact)
	}
}

// ---- Content interface ----

func (c *LicenseContent) Init(parent win.HWND) {
	c.hParent = parent

	// fontlar
	c.fontTitle = createFont("Segoe UI Semibold", 13, 600)
	c.fontCardBig = createFont("Segoe UI Semibold", 16, 600)
	c.fontLabel = createFont("Segoe UI", 9, 400)
	c.fontValue = createFont("Segoe UI Semibold", 11, 600)

	// grid yerleşimi
	const pad int32 = 16
	const rowGap int32 = 12

	// parent genişliği
	var rc win.RECT
	win.GetClientRect(parent, &rc)
	w := rc.Right - rc.Left

	// Soldaki sütun x
	leftX := pad
	rightX := w/2 + 8

	// Y başlangıç (kartın altından sonra)
	y := int32(160)

	// satır 1: Yazılım / Süre
	c.lblSoftware = staticLabel(parent, leftX, y, "Yazılım")
	c.valSoftware = staticValue(parent, leftX, y+16, c.data.Software, c.fontValue)

	c.lblDuration = staticLabel(parent, rightX, y, "Süre")
	c.valDuration = staticValue(parent, rightX, y+16, c.data.Duration, c.fontValue)

	y += 16 + 24 + rowGap

	// satır 2: Kullanıcı / Firma
	c.lblUser = staticLabel(parent, leftX, y, "Kullanıcı")
	c.valUser = staticValue(parent, leftX, y+16, c.data.UserName, c.fontValue)

	c.lblCompany = staticLabel(parent, rightX, y, "Firma")
	c.valCompany = staticValue(parent, rightX, y+16, c.data.Company, c.fontValue)

	y += 16 + 24 + rowGap

	// satır 3: İletişim / Sağlayıcı İletişim
	c.lblContact = staticLabel(parent, leftX, y, "İletişim")
	c.valContact = staticValue(parent, leftX, y+16, c.data.Contact, c.fontValue)

	c.lblPContact = staticLabel(parent, rightX, y, "Sağlayıcı İletişim")
	c.valPContact = staticValue(parent, rightX, y+16, c.data.ProviderContact, c.fontValue)

	y += 16 + 24 + rowGap

	// satır 4: Sağlayıcı (tek satır)
	c.lblProvider = staticLabel(parent, leftX, y, "Sağlayıcı")
	c.valProvider = staticValue(parent, leftX, y+16, c.data.Provider, c.fontValue)

	// label fontlarını uygula
	setFontIf(c.lblSoftware, c.fontLabel)
	setFontIf(c.lblDuration, c.fontLabel)
	setFontIf(c.lblUser, c.fontLabel)
	setFontIf(c.lblCompany, c.fontLabel)
	setFontIf(c.lblContact, c.fontLabel)
	setFontIf(c.lblProvider, c.fontLabel)
	setFontIf(c.lblPContact, c.fontLabel)
}

func setFontIf(h win.HWND, f win.HFONT) {
	if h != 0 && f != 0 {
		win.SendMessage(h, win.WM_SETFONT, uintptr(f), 1)
	}
}

func staticLabel(parent win.HWND, x, y int32, text string) win.HWND {
	h := win.CreateWindowEx(0, syscallString("STATIC"), syscallString(text),
		win.WS_CHILD|win.WS_VISIBLE,
		x, y, 200, 16, parent, 0, win.HINSTANCE(win.GetWindowLong(parent, win.GWL_HINSTANCE)), nil)
	return h
}

func staticValue(parent win.HWND, x, y int32, text string, font win.HFONT) win.HWND {
	h := win.CreateWindowEx(0, syscallString("STATIC"), syscallString(text),
		win.WS_CHILD|win.WS_VISIBLE,
		x, y, 260, 22, parent, 0, win.HINSTANCE(win.GetWindowLong(parent, win.GWL_HINSTANCE)), nil)
	setFontIf(h, font)
	return h
}

func (c *LicenseContent) HandleCommand(wParam, lParam uintptr) bool { return false }
func (c *LicenseContent) OnShow()                                   {}
func (c *LicenseContent) OnHide()                                   {}
func (c *LicenseContent) Dispose()                                  {}

func (c *LicenseContent) OnResize(width, height int32) {
	// basit yeniden yerleşim: değerleri aynı oranda taşı
	// (gerekirse tam responsive hesap yapabilirsin)
}

// ---- Painter ----

func (c *LicenseContent) Paint(hdc win.HDC, rc win.RECT) {
	// renkler (0x00BBGGRR)
	bgCard := uint32(0x00F6F7F9)  // açık gri
	bgBadge := uint32(0x00E6F4EA) // açık yeşil
	border := uint32(0x00DADDE2)  // ince kenar
	textDark := uint32(0x00353535)
	textMuted := uint32(0x006A6E73)
	textSuccess := uint32(0x002E7D32)

	// Başlık
	setBkMode(hdc, 2) // TRANSPARENT

	var headerRC = win.RECT{Left: 16, Top: 10, Right: rc.Right - 16, Bottom: 40}
	titleFont := createFont("Segoe UI Semibold", 13, 600)
	oldObj := setFont(hdc, titleFont)
	setTextColor(hdc, textDark)
	drawText(hdc, "Lisans bilgileri", &headerRC, win.DT_LEFT|win.DT_SINGLELINE|win.DT_VCENTER)

	// Rozet
	badgeW, badgeH := int32(68), int32(24)
	badgeRect := win.RECT{
		Left:   rc.Right - 16 - badgeW,
		Top:    8,
		Right:  rc.Right - 16,
		Bottom: 8 + badgeH,
	}
	brushBadge := createBrush(bgBadge)
	fillRoundedRect(hdc, badgeRect, 10, brushBadge, border)
	procDeleteObject.Call(uintptr(brushBadge))

	// rozet metni
	setTextColor(hdc, textSuccess)
	drawText(hdc, c.data.StatusText, &badgeRect, win.DT_CENTER|win.DT_SINGLELINE|win.DT_VCENTER)

	// Kart: Expire / Kalan gün
	cardRect := win.RECT{Left: 16, Top: 48, Right: rc.Right - 16, Bottom: 132}
	brushCard := createBrush(bgCard)
	fillRoundedRect(hdc, cardRect, 14, brushCard, border)
	procDeleteObject.Call(uintptr(brushCard))

	// ↓↓↓ BEYAZ PANEL: liste bölümünün arkasını beyaza boya
	white := createBrush(0x00FFFFFF) // BGR
	panel := win.RECT{Left: 16, Top: 140, Right: rc.Right - 16, Bottom: rc.Bottom - 12}
	fillRect(hdc, &panel, white)
	procDeleteObject.Call(uintptr(white))
	// ↑↑↑

	// Kart içi yazılar
	// Sütun 1 (sol): "Sona erme tarihi" + tarih
	leftCol := cardRect
	leftCol.Right = (cardRect.Left + cardRect.Right) / 2

	setTextColor(hdc, textMuted)
	labelFont := createFont("Segoe UI", 10, 400)
	setFont(hdc, labelFont)
	l1 := win.RECT{Left: leftCol.Left + 16, Top: leftCol.Top + 10, Right: leftCol.Right - 12, Bottom: leftCol.Top + 28}
	drawText(hdc, "Sona erme tarihi", &l1, win.DT_LEFT|win.DT_SINGLELINE|win.DT_VCENTER)

	setTextColor(hdc, textDark)
	valueBig := createFont("Segoe UI Semibold", 16, 600)
	setFont(hdc, valueBig)
	l1v := win.RECT{Left: leftCol.Left + 16, Top: l1.Bottom + 4, Right: leftCol.Right - 12, Bottom: leftCol.Bottom}
	drawText(hdc, c.data.ExpireDate, &l1v, win.DT_LEFT|win.DT_SINGLELINE|win.DT_VCENTER)

	// Sütun 2 (sağ): "Kalan gün" + sayı
	rightCol := cardRect
	rightCol.Left = leftCol.Right

	setFont(hdc, labelFont)
	setTextColor(hdc, textMuted)
	r1 := win.RECT{Left: rightCol.Left + 16, Top: rightCol.Top + 10, Right: rightCol.Right - 16, Bottom: rightCol.Top + 28}
	drawText(hdc, "Kalan gün", &r1, win.DT_LEFT|win.DT_SINGLELINE|win.DT_VCENTER)

	setFont(hdc, valueBig)
	setTextColor(hdc, textDark)
	r1v := win.RECT{Left: rightCol.Left + 16, Top: r1.Bottom + 4, Right: rightCol.Right - 16, Bottom: rightCol.Bottom}
	drawText(hdc, c.data.RemainingDays, &r1v, win.DT_LEFT|win.DT_SINGLELINE|win.DT_VCENTER)

	// fontları geri bırak
	setFont(hdc, win.HFONT(oldObj))
	procDeleteObject.Call(uintptr(titleFont))
	procDeleteObject.Call(uintptr(labelFont))
	procDeleteObject.Call(uintptr(valueBig))
}
