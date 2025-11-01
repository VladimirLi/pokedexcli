package pokeapi

import (
	"errors"
	"io"
	"net/http"
)

func (c *Client) getCached(url string) ([]byte, error) {
	data, ok := c.cache.Get(url)
	if ok {
		return data, nil
	}

	req, err := http.Get(url)
	if err != nil {
		return nil, err
	}

	defer req.Body.Close()
	if req.StatusCode != 200 {
		return nil, errors.New("request failed")
	}

	data, err = io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	c.cache.Add(url, data)
	return data, nil
}
