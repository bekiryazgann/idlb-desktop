package api

import "github.com/go-resty/resty/v2"

func getClient(bearer ...string) *resty.Client {
	client := resty.New().
		SetBaseURL("https://api.istanbuldiagnostic.com/").
		SetHeader("Content-Type", "application/json")

	if len(bearer) > 0 && bearer[0] != "" {
		client.SetHeader("Authorization", "Bearer "+bearer[0])
	}

	return client
}
