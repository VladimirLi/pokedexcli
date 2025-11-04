package pokeapi

import (
	"encoding/json"
	"fmt"
)

func (c *Client) GetPokemonByName(name string) (Pokemon, error) {
	url := fmt.Sprintf("%s/%s/%s", baseUrl, "pokemon", name)
	data, err := c.getCached(url)
	if err != nil {
		return Pokemon{}, err
	}
	return bytesToGetPokemonResponse(data)
}

func bytesToGetPokemonResponse(data []byte) (Pokemon, error) {
	var response Pokemon

	if err := json.Unmarshal(data, &response); err != nil {
		return Pokemon{}, err
	}
	return response, nil
}
