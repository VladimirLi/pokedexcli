package pokeapi

import (
	"encoding/json"
	"fmt"
)

func (c *Client) GetPokemonByName(name string) (GetPokemonResponse, error) {
	url := fmt.Sprintf("%s/%s/%s", baseUrl, "pokemon", name)
	data, err := c.getCached(url)
	if err != nil {
		return GetPokemonResponse{}, err
	}
	return bytesToGetPokemonResponse(data)
}

func bytesToGetPokemonResponse(data []byte) (GetPokemonResponse, error) {
	var response GetPokemonResponse

	if err := json.Unmarshal(data, &response); err != nil {
		return GetPokemonResponse{}, err
	}
	return response, nil
}
