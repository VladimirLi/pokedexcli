package pokeapi

func (c *Client) ListLocations(pageUrl *string) (RespLocations, error) {
	url := baseUrl + "/location-area"
	if pageUrl != nil {
		url = *pageUrl
	}
	return c.getCached(url)
}
