package license

import (
	"fmt"
	"strconv"
	"time"

	"github.com/bekiryazgann/idlb/internal/db"
	"github.com/bekiryazgann/idlb/internal/jwt"
)

func ExpireDateControl() bool {
	licenseKey := db.GetKv("license_token")
	decodeJwt := jwt.Decode(licenseKey)
	expiresDate := jwt.GetNested(decodeJwt, "license", "expiresAt")

	expireStr := fmt.Sprintf("%v", expiresDate)

	expireTime, _ := time.Parse(time.RFC3339Nano, expireStr)

	now := time.Now()

	daysLeft := int(expireTime.Sub(now).Hours() / 24)
	db.SetKv("days_left", strconv.Itoa(daysLeft))

	isExpired := now.After(expireTime)
	if isExpired {
		fmt.Println("Lisans süresi dolmuş! Expire işlemi yapılmalı.")
		return false
	}

	if daysLeft <= 15 {
		fmt.Println("Lisansın bitimine 15 gün veya daha az kaldı! Bildirim göster.")
	}

	return true
}
