package hwid

import (
	"github.com/sandipmavani/hardwareid"
)

func GetHwid() string {
	appID := "com.istanbuldiagnostic.license.idlb"
	id, err := hardwareid.ProtectedID(appID)
	if err != nil {
	}
	return id
}
