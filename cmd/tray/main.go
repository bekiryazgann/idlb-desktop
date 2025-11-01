//go:build windows

package main

import (
	"log"

	"github.com/bekiryazgann/idlb/assets"
	"github.com/bekiryazgann/idlb/internal/db"
	"github.com/bekiryazgann/idlb/internal/gui"
	"github.com/bekiryazgann/idlb/internal/notification"
	"github.com/lutischan-ferenc/systray"
)

var (
	hwid      string = ""
	expiresAt string = ""
)

func onReady() {
	if len(assets.Icon) > 0 {
		systray.SetIcon(assets.Icon)
	}

	systray.SetTitle("IDLB")
	systray.SetTooltip("IDLB Lisans")

	systray.SetMenuNil()

	// içerik ata
	gui.SetContent(refreshData())

	gui.SetSize(340, 360)

	systray.SetOnClick(func(_ systray.IMenu) {
		gui.OpenWindow()
	})
	systray.SetOnRClick(func(menu systray.IMenu) {
		err := menu.ShowMenu()
		if err != nil {
			return
		}
	})
	systray.AddMenuItem("Çıkış", "").Click(func() {
		systray.Quit()
	})
	systray.AddMenuItem("Arkaplan At", "").Click(func() {
		notification.Notify("IDLB", "Arkaplan başarıyla atıldı")
	})
	systray.AddMenuItem("Yenile", "").Click(func() {
		gui.HideWindow()
		gui.SetContent(refreshData())
		gui.OpenWindow()
	})
}

func onExit() {

}

func main() {
	systray.Run(onReady, onExit)
}

func refreshData() *gui.LicenseContent {
	if _, err := db.Open(); err != nil {
		log.Fatal(err)
	}
	hwid = db.GetKv("hwid")

	db.Close()

	return gui.NewLicenseContent(gui.LicenseData{
		StatusText:      "Geçerli",
		ExpireDate:      "22.10.2025",
		RemainingDays:   "361",
		Software:        "team-viewer-test",
		Duration:        "one",
		UserName:        "Halil Sezai",
		Company:         hwid,
		Contact:         "+90 556 722 56 77",
		Provider:        "İstanbul Diagnostic",
		ProviderContact: "+90 551 722 56 77",
	})
}
