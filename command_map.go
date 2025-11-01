package main

import (
	"fmt"

	"github.com/VladimirLi/pokedexcli/internal/pokeapi"
)

func commandMap(conf *config, _ string) error {
	client := &conf.pokeApiClient
	resp, err := client.ListLocations(conf.nextUrl)
	if err != nil {
		return err
	}
	printLocations(resp)
	conf.nextUrl = &resp.Next
	conf.previousUrl = &resp.Previous
	return nil

}

func commandMapb(conf *config, _ string) error {
	client := &conf.pokeApiClient
	prevUrl := conf.previousUrl
	if prevUrl == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	resp, err := client.ListLocations(conf.nextUrl)
	if err != nil {
		return err
	}

	printLocations(resp)
	conf.nextUrl = &resp.Next
	conf.previousUrl = &resp.Previous
	return nil
}

func printLocations(response pokeapi.LocationsResponse) {

	locations := response.Results
	for _, location := range locations {
		fmt.Println(location.Name)
	}
}
