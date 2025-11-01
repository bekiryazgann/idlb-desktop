package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	fyneDialog "fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/bekiryazgann/idlb/assets"
	"github.com/bekiryazgann/idlb/internal/db"
	"github.com/bekiryazgann/idlb/internal/hwid"
	"golang.org/x/sys/windows"

	// Windows Explorer dosya seçici
	"github.com/sqweek/dialog"
)

const (
	InstallRoot = `C:\Program Files\IDLB`

	AgentSvcName = "IDLB-Agent"
	AgentExeName = "idlb-agent.exe"
	TrayExeName  = "idlb-tray.exe"
)

func utf16Ptr(s string) *uint16 {
	p, _ := windows.UTF16PtrFromString(s)
	return p
}

var (
	modShell32        = windows.NewLazySystemDLL("shell32.dll")
	procShellExecuteW = modShell32.NewProc("ShellExecuteW")
)

func main() {
	a := app.New()
	a.SetIcon(fyne.NewStaticResource("app.png", assets.Icon))
	w := a.NewWindow("Kurulum Sihirbazı")
	w.Resize(fyne.NewSize(600, 720))
	w.CenterOnScreen()

	// --- Model ---
	paths := make([]string, 0, 8)

	// Liste nesnesini önceden ilan et (closure'larda kullanılacak)
	var pathsList *widget.List

	// --- Lisans alanı ---
	licenseEntry := widget.NewEntry()
	licenseEntry.SetPlaceHolder("XXXXX-XXXXX-XXXXX-XXXXX")
	licenseCard := widget.NewCard("", "Lisans Anahtarı", licenseEntry)

	// --- Header (Path | İşlem) ---
	header := container.NewHBox(
		widget.NewLabelWithStyle("Path", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		layout.NewSpacer(),
		widget.NewLabelWithStyle("İşlem", fyne.TextAlignTrailing, fyne.TextStyle{Bold: true}),
	)

	// --- Liste: her satır [Label(path) ... Spacer ... Button(Sil)] ---
	pathsList = widget.NewList(
		func() int { return len(paths) },
		func() fyne.CanvasObject {
			lbl := widget.NewLabel("")
			btnDelete := widget.NewButtonWithIcon("Sil", theme.DeleteIcon(), nil)
			btnDelete.Importance = widget.LowImportance
			return container.NewHBox(lbl, layout.NewSpacer(), btnDelete)
		},
		func(i widget.ListItemID, obj fyne.CanvasObject) {
			row := obj.(*fyne.Container)
			lbl := row.Objects[0].(*widget.Label)
			btnDelete := row.Objects[2].(*widget.Button)

			lbl.SetText(paths[i])
			btnDelete.OnTapped = func() {
				// i. elemanı sil
				paths = append(paths[:i], paths[i+1:]...)
				pathsList.Refresh() // tek satırda değişse bile tüm listeyi tazelemek güvenli
			}
		},
	)

	// --- Ekle (Explorer ile) ---
	btnAdd := widget.NewButton("Ekle", func() {
		filename, err := dialog.
			File().
			Title("Program dosyasını seç").
			Filter("Tüm Dosyalar", "*").
			// .Filter("Çalıştırılabilir", "exe").
			Load()
		if err != nil || filename == "" {
			return
		}
		paths = append(paths, filename)
		pathsList.Refresh()
	})

	// Paths alanı: üstte Ekle + Header, ortada liste
	pathsCard := widget.NewCard(
		"", "Program Paths",
		container.NewBorder(
			container.NewVBox(container.NewHBox(btnAdd), header),
			nil, nil, nil,
			pathsList,
		),
	)

	// --- Alt butonlar: İptal / Başlat ---
	btnCancel := widget.NewButton("İptal", func() { w.Close() })
	btnStart := widget.NewButton("Başlat", func() {
		fyneDialog.ShowConfirm("Emin misiniz?",
			"Kurulumu başlatmak istiyor musunuz?",
			func(yes bool) {
				if yes {
					setup(licenseEntry.Text, paths, w)
				}
			},
			w,
		)
	})

	bottomBar := container.NewHBox(layout.NewSpacer(), btnCancel, btnStart)

	// --- Ana düzen ---
	root := container.NewBorder(licenseCard, bottomBar, nil, nil, pathsCard)
	w.SetContent(container.NewPadded(root))
	w.ShowAndRun()
}

func showInfo(w fyne.Window, title, msg string) {
	fyneDialog.ShowInformation(title, msg, w)
}

func showWarn(w fyne.Window, msg string) {
	fyneDialog.ShowCustom("Uyarı", "Kapat", widget.NewLabel(msg), w)
}

func setup(licenseKey string, paths []string, window fyne.Window) {
	if len(licenseKey) < 1 {
		showWarn(window, "Lisans anahtarı boş bırakılamaz.")
		return
	}
	if len(paths) < 1 {
		showWarn(window, "Kurulum için en az bir program dosyası seçilmeli.")
		return
	}
	fmt.Println("Kurulum Resmi Olarak Başladı")

	if _, err := db.Open(); err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	db.SetKv("license_token", licenseKey)
	db.SetKv("hwid", hwid.GetHwid())

	for _, path := range paths {
		db.AddProgramPath(path)
	}

	dstAgent := filepath.Join(InstallRoot, AgentExeName)
	dstTray := filepath.Join(InstallRoot, TrayExeName)

	os.Mkdir(InstallRoot, 0o755)

	if len(assets.AgentExe) == 0 || len(assets.TrayExe) == 0 {
		showWarn(window, "Gomulu executables bulunamadi (Agent/Tray bos). Once build-all.bat calistirin.")
		return
	}
	if err := os.WriteFile(dstAgent, assets.AgentExe, 0o644); err != nil {
		showWarn(window, "agent yazilamadi")
		fmt.Println("---------------")
		fmt.Println("agent")
		fmt.Println(err)
		fmt.Println("---------------")
		return
	}
	if err := os.WriteFile(dstTray, assets.TrayExe, 0o644); err != nil {
		showWarn(window, "tray yazilamadi")
		fmt.Println("---------------")
		fmt.Println("tray")
		fmt.Println(err)
		fmt.Println("---------------")
		return
	}
	exec.Command(dstAgent, "install")
	showInfo(window, "Kurulum tamamlandı", "Kurulum başarıyla tamamlandı. Setup'ı kapatabilirsiniz.")
}

func EnsureNewDir(path string) error {
	path = filepath.Clean(path)

	// Var mı?
	if fi, err := os.Stat(path); err == nil {
		// Var: dosya mı klasör mü fark etmez -> hata
		if fi.IsDir() {
			return fmt.Errorf("dizin zaten var: %s", path)
		}
		return fmt.Errorf("aynı isimde dosya var: %s", path)
	} else if !errors.Is(err, os.ErrNotExist) {
		// Stat başka bir hatayla döndü
		return fmt.Errorf("yol kontrolü yapılamadı: %w", err)
	}

	// Yok: oluşturalım
	if err := os.MkdirAll(path, 0o755); err != nil {
		return fmt.Errorf("dizin oluşturulamadı: %w", err)
	}
	return nil
}
