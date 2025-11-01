package pokeapi

import "encoding/json"

func (c *Client) ListLocations(pageUrl *string) (LocationsResponse, error) {
	url := baseUrl + "/location-area"
	if pageUrl != nil {
		url = *pageUrl
	}
	data, err := c.getCached(url)
	if err != nil {
		return LocationsResponse{}, err
	}
	return bytesToRespLocations(data)
}

func bytesToRespLocations(data []byte) (LocationsResponse, error) {
	var response LocationsResponse
	if err := json.Unmarshal(data, &response); err != nil {
		return LocationsResponse{}, err
	}
	return response, nil
}
