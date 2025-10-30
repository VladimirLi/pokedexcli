package pokeapi

import (
	"encoding/json"
	"errors"
	"net/http"
)

func (c *Client) ListLocations(pageUrl *string) (RespLocations, error) {
	url := baseUrl + "/location-area"
	if pageUrl != nil {
		url = *pageUrl
	}

	req, err := http.Get(url)
	if err != nil {
		return RespLocations{}, err
	}
	defer req.Body.Close()
	if req.StatusCode != 200 {
		return RespLocations{}, errors.New("request failed")
	}

	var responseData RespLocations
	decoder := json.NewDecoder(req.Body)
	if err := decoder.Decode(&responseData); err != nil {
		return RespLocations{}, err
	}

	return responseData, nil
}
