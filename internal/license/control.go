package license

import (
	"fmt"
	"time"

	"github.com/bekiryazgann/idlb/internal/api"
	"github.com/bekiryazgann/idlb/internal/db"
	"github.com/bekiryazgann/idlb/internal/hwid"
)

func hwidControl() bool {
	hwidValue := db.GetKv("hwid")
	if hwidValue == "" {
		return false
	}

	if hwid.GetHwid() != hwidValue {
		return false
	}

	return true
}

func Control() {
	if !hwidControl() {
		fmt.Println("hwidControl expire Ediyor")
		Expire()
	}
	if !ExpireDateControl() {
		fmt.Println("ExpireDateControl expire Ediyor")
		Expire()
	}
	if api.IsOnline() {
		if !api.CheckWithApi() {
			fmt.Println("CheckWithApi expire Ediyor")
			Expire()
		}
	}
	time.Sleep(10 * time.Second)
}
