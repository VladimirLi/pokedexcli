package main

import (
	"fmt"
)

func commandExplore(conf *config, location string) error {
	fmt.Printf("Exploring %s...\n", location)
	client := &conf.pokeApiClient
	resp, err := client.ListPokemonsInLocation(location)
	if err != nil {
		return err
	}
	fmt.Println("Found Pokemon:")
	for _, encounter := range resp.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}
	return nil
}
