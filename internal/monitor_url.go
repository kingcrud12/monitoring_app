package monitorurl

import (
	"fmt"
	"net/http"
)

func Monitor(url string) (int, error) {
	resp, err := http.Get(url)
	if err != nil {
		return 0, fmt.Errorf("connection failed : %v", err)
	}

	defer resp.Body.Close()

	return resp.StatusCode, nil
}
