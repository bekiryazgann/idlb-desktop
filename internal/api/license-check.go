package api

import (
	"encoding/json"

	"github.com/bekiryazgann/idlb/internal/db"
	"github.com/bekiryazgann/idlb/internal/notification"
	"github.com/go-resty/resty/v2"
)

type User struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

func CheckWithApi() bool {
	res, _ := Request()

	var user User
	json.Unmarshal(res.Body(), &user)

	if !user.Status {
		notification.ExpiredLicense(user.Message)
	}

	return user.Status
}

func Request() (*resty.Response, error) {
	licenseToken := db.GetKv("license_token")
	client := getClient(licenseToken)

	return client.
		R().
		Post("/license-check")
}
