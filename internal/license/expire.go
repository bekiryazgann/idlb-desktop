package license

import (
	"fmt"
	"time"

	"github.com/bekiryazgann/idlb/internal/archive"
	"github.com/bekiryazgann/idlb/internal/db"
	"github.com/bekiryazgann/idlb/internal/file"
	"github.com/bekiryazgann/idlb/internal/killer"
	"github.com/bekiryazgann/idlb/internal/notification"
)

var ZipPath string
var ProgramPaths []string
var TempDir string

// 1. [x] dosyaları temp klasöre alacağız
// 2. [x] program_paths'i json olarak temp dizine koyacağız.
// 3. [x] dosyaları temp kalsörden zip arşivine koyacağız ve zip dosyasını %appdata% ya koyacağız.
// 4. [x] geriye kalan dosyaları kontrol edip açıksa kapatıp (görevi sonlandırıp) sileceğiz
func Expire() {
	ProgramPaths = db.GetProgramPaths()
	TempDir, _ = file.CopyFilesToTemp(ProgramPaths)

	err := file.WriteArrayJSON(ProgramPaths, TempDir+"/paths.json", true)
	if err != nil {
		return
	}

	ZipPath, err = archive.CreateZip(TempDir, "3619af96496e440666af3202d3efde8b")
	if err != nil {
		_ = fmt.Errorf("there was a problem creating zip file", err)
	}

	err = file.DeleteFile(TempDir)
	if err != nil {
		_ = fmt.Errorf("there was a problem deleting the temporary file", err)
	}

	for _, element := range ProgramPaths {
		err := killer.EnsureProcessStoppedByPath(element, true)
		if err != nil {
			_ = fmt.Errorf("there was a problem stopping proccess", err)
		}
		time.Sleep(3 * time.Second)
		err = file.DeleteFile(element)
		if err != nil {
			_ = fmt.Errorf("there was a problem deleting the original file", err)
		}
	}

	if CheckFilesDelete() {
		db.SetKv("expiredAt", time.Now().UTC().Format("2006-01-02 15:04:05"))
		fmt.Println("v Dosyalar silinmiş")
	} else {
		fmt.Println("x Dosyalar silinememiş")
		notification.Notify("Lisans Yöneticisi", "Lisansınızın süresi dolmuştur. Lütfen satıcıyla iletişime geçin.")
	}

	fmt.Println(ZipPath)
}

func CheckFilesDelete() bool {
	for _, element := range ProgramPaths {
		stat, _ := file.FileExists(element)
		if stat {
			return false
		} else {
			return true
		}
	}
	return false
}
