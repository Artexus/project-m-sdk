package rest

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"

	"github.com/Artexus/project-m-sdk/internal/constant"
	"github.com/pkg/errors"
)

type Request struct {
	URL    string
	Params [][]string
}

type Client struct {
	client *http.Client
}

func NewClient() *Client {
	return &Client{
		client: constant.NewClient(),
	}
}

func (c Client) Get(req Request) (body json.RawMessage, err error) {
	parsedURL, err := url.Parse(req.URL)
	if err != nil {
		err = errors.Wrap(err, "invalid url")
		return
	}

	values := parsedURL.Query()
	log.Println(req.Params)
	log.Println(req.URL)

	for i := range req.Params {
		values.Add(req.Params[i][0], req.Params[i][1])
	}

	parsedURL.RawQuery = values.Encode()
	request := http.Request{
		Method: http.MethodGet,
		URL:    parsedURL,
	}

	resp, err := c.client.Do(&request)
	if err != nil {
		err = errors.Wrap(err, "http: failed to fetch data")
		return
	}

	body, _ = io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		err = errors.New(fmt.Sprint("error while fetching data: ", string(body)))
		return
	}

	return
}
