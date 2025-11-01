package pokeapi

import "encoding/json"

func (c *Client) ListPokemonsInLocation(location string) (PokemonsInLocationsResponse, error) {
	url := baseUrl + "/location-area/" + location

	data, err := c.getCached(url)
	if err != nil {
		return PokemonsInLocationsResponse{}, err
	}

	var response PokemonsInLocationsResponse
	if err := json.Unmarshal(data, &response); err != nil {
		return PokemonsInLocationsResponse{}, err
	}

	return response, nil
}
