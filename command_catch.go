package main

import (
	"fmt"
	"math/rand"
)

func commandCatch(conf *config, pokemonName string) error {
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)
	client := &conf.pokeApiClient

	pokemon, err := client.GetPokemonByName(pokemonName)
	if err != nil {
		return err
	}

	didCatch := (float32(rand.Intn(pokemon.BaseExp)) / float32(pokemon.BaseExp)) >= float32(0.5)
	if !didCatch {
		fmt.Printf("%s escaped!\n", pokemonName)
		return nil
	}
	fmt.Printf("%s was caught!\n", pokemonName)
	fmt.Println("You may now inspect it with the inspect command.")
	conf.pokedex[pokemonName] = pokemon
	return nil
}
