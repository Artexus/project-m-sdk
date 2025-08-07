package constant

import (
	"net/http"
	"time"
)

var client *http.Client

func NewClient() *http.Client {
	if client != nil {
		return client
	}

	client = &http.Client{
		Timeout: 10 * time.Second,
	}

	return client
}
