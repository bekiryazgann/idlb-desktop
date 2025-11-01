package api

func IsOnline() bool {
	client := getClient()
	
	resp, err := client.R().
		Get("/")
	if err != nil {
		panic(err)
	}

	if resp.StatusCode() == 200 {
		return true
	} else {
		return false
	}
}
