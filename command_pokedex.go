package main

import "fmt"

func commandPokedex(conf *config, _ string) error {
	fmt.Println("Your Pokedex:")
	for pokemonName := range conf.pokedex {
		fmt.Printf(" -%s\n", pokemonName)
	}

	return nil
}
