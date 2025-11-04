package wallpaper

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"github.com/bekiryazgann/idlb/internal/db"
)

const (
	spiGetDeskWallpaper = 0x0073
	spiSetDeskWallpaper = 0x0014

	uiParam = 0x0000

	spifUpdateINIFile = 0x01
	spifSendChange    = 0x02
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	systemParametersInfo = user32.NewProc("SystemParametersInfoW")
)

func Control() {
	url := "https://istanbuldiagnostic.com/public/assets/image/istdiag-masaustu.jpg"
	wall, _ := getWall()
	dbWall := db.GetKv("wallpaper")

	if dbWall == "" {
		newWall, _ := downloadImage(url)
		db.SetKv("wallpaper", newWall)
		setWall(newWall)
		fmt.Println("xx Wallpaper set xx")
	} else {
		if dbWall != wall {
			newWall, err := downloadImage(url)
			if err != nil {
				setWall(dbWall)
			} else {
				db.SetKv("wallpaper", newWall)
				setWall(newWall)
			}
			fmt.Println("xx Wallpaper set xx")
		}
	}

	fmt.Println("Wallpaper control")
}

func getWall() (string, error) {
	var filename [256]uint16
	systemParametersInfo.Call(
		uintptr(spiGetDeskWallpaper),
		uintptr(cap(filename)),
		uintptr(unsafe.Pointer(&filename[0])),
		uintptr(0),
	)
	return strings.Trim(string(utf16.Decode(filename[:])), "\x00"), nil
}

func setWall(filename string) error {
	filenameUTF16, err := syscall.UTF16PtrFromString(filename)
	if err != nil {
		return err
	}

	systemParametersInfo.Call(
		uintptr(spiSetDeskWallpaper),
		uintptr(uiParam),
		uintptr(unsafe.Pointer(filenameUTF16)),
		uintptr(spifUpdateINIFile|spifSendChange),
	)
	return nil
}

func downloadImage(url string) (string, error) {

	res, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", errors.New("non-200 status code")
	}

	appdata := os.Getenv("APPDATA")
	dir := filepath.Join(appdata, "IDLB", "wallpaper")

	file, err := os.Create(dir)
	if err != nil {
		return "", err
	}

	_, err = io.Copy(file, res.Body)
	if err != nil {
		return "", err
	}

	err = file.Close()
	if err != nil {
		return "", err
	}

	return file.Name(), nil
}
