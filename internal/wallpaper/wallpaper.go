package wallpaper

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	_ "time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	SPI_SETDESKWALLPAPER = 0x0014
	SPIF_UPDATEINIFILE   = 0x0001
	SPIF_SENDWININICHANGE= 0x0002

	// Broadcast
	HWND_BROADCAST       = 0xffff
	WM_SETTINGCHANGE     = 0x001A
	SMTO_ABORTIFHUNG     = 0x0002
)

var (
	user32                        = windows.NewLazySystemDLL("user32.dll")
	procSystemParametersInfoW     = user32.NewProc("SystemParametersInfoW")
	procSendMessageTimeoutW       = user32.NewProc("SendMessageTimeoutW")
	kernel32                      = windows.NewLazySystemDLL("kernel32.dll")
	procWTSGetActiveConsoleSessionId = kernel32.NewProc("WTSGetActiveConsoleSessionId")
)

func utf16PtrFromString(s string) *uint16 {
	p, _ := windows.UTF16PtrFromString(s)
	return p
}

// --- Desktop Wallpaper ---

func SetDesktopWallpaper(absPath string) error {
	r, _, err := procSystemParametersInfoW.Call(
		uintptr(SPI_SETDESKWALLPAPER),
		0,
		uintptr(unsafe.Pointer(utf16PtrFromString(absPath))),
		uintptr(SPIF_UPDATEINIFILE|SPIF_SENDWININICHANGE),
	)
	if r == 0 {
		return fmt.Errorf("SystemParametersInfoW failed: %v", err)
	}
	// Ek olarak registry’i de güncelle (çoğu zaman SPI zaten yazar)
	k, _, e := registry.CreateKey(registry.CURRENT_USER, `Control Panel\Desktop`, registry.SET_VALUE)
	if e == nil {
		defer k.Close()
		_ = k.SetStringValue("Wallpaper", absPath)
	}
	broadcastDesktopChange()
	return nil
}

func GetDesktopWallpaper() (string, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Control Panel\Desktop`, registry.QUERY_VALUE)
	if err != nil {
		return "", err
	}
	defer k.Close()
	v, _, err := k.GetStringValue("Wallpaper")
	return v, err
}

// Desktop ayarı değişti bildirimini yay
func broadcastDesktopChange() {
	procSendMessageTimeoutW.Call(
		HWND_BROADCAST,
		WM_SETTINGCHANGE,
		0,
		uintptr(unsafe.Pointer(utf16PtrFromString(`Control Panel\Desktop`))),
		SMTO_ABORTIFHUNG,
		uintptr(5000),
		0,
	)
}

// --- Lock Screen (Policy) ---

// Pro/Edu/Enterprise: HKLM\SOFTWARE\Policies\Microsoft\Windows\Personalization
// REG_SZ LockScreenImage = "C:\path\to\wall.jpg"
// DWORD  NoChangingLockScreen = 1 (opsiyonel, kullanıcıya kapatır)
func EnforceLockScreenPolicy(absPath string) error {
	k, _, err := registry.CreateKey(registry.LOCAL_MACHINE,
		`SOFTWARE\Policies\Microsoft\Windows\Personalization`, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("open policy key: %w", err)
	}
	defer k.Close()

	if err := k.SetStringValue("LockScreenImage", absPath); err != nil {
		return fmt.Errorf("set LockScreenImage: %w", err)
	}
	// Kullanıcı değişimini yasakla (isteğe bağlı)
	_ = k.SetDWordValue("NoChangingLockScreen", 1)

	// Grup ilkelerini tetikle (hızlı yol). gpupdate zorlar; yönetici gerekli.
	// Sessiz ve hızlı olması için kısa timeout ile çalıştırıyoruz.
	cmd := exec.Command("gpupdate", "/target:computer", "/force")
	_ = cmd.Run()
	return nil
}

func GetLockScreenPolicy() (string, error) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE,
		`SOFTWARE\Policies\Microsoft\Windows\Personalization`, registry.QUERY_VALUE)
	if err != nil {
		return "", err
	}
	defer k.Close()
	v, _, err := k.GetStringValue("LockScreenImage")
	return v, err
}

// --- Yardımcılar ---

func mustAbs(p string) string {
	ap, err := filepath.Abs(p)
	if err != nil {
		return p
	}
	return ap
}

func isAdmin() bool {
	// Basit kontrol: HKLM yazma yeteneği. Başarısızsa admin değildir.
	k, _, err := registry.CreateKey(registry.LOCAL_MACHINE,
		`SOFTWARE\_idlb_admin_probe`, registry.SET_VALUE)
	if err != nil {
		return false
	}
	k.Close()
	_ = registry.DeleteKey(registry.LOCAL_MACHINE, `SOFTWARE\_idlb_admin_probe`)
	return true
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Kullanım:
