package pokeapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

func (c *Client) getCached(url string) (RespLocations, error) {
	data, ok := c.cache.Get(url)
	if ok {
		return bytesToRespLocations(data)
	}

	req, err := http.Get(url)
	if err != nil {
		return RespLocations{}, err
	}

	defer req.Body.Close()
	if req.StatusCode != 200 {
		return RespLocations{}, errors.New("request failed")
	}

	data, err = io.ReadAll(req.Body)
	if err != nil {
		return RespLocations{}, err
	}
	c.cache.Add(url, data)
	return bytesToRespLocations(data)
}

func bytesToRespLocations(data []byte) (RespLocations, error) {
	var response RespLocations
	if err := json.Unmarshal(data, &response); err != nil {
		return RespLocations{}, err
	}
	return response, nil
}
