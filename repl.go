package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/VladimirLi/pokedexcli/internal/pokeapi"
)

func startRepl() {
	supportedCommands := getCommands()
	conf := config{pokeApiClient: pokeapi.NewClient(5 * time.Second),
		pokedex: map[string]pokeapi.Pokemon{}}
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		cleanedInput := cleanInput(input)
		if len(cleanedInput) == 0 {
			continue
		}
		cmdStr := cleanedInput[0]
		cmd, ok := supportedCommands[cmdStr]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}
		arg := ""
		if len(cleanedInput) > 1 {
			arg = cleanedInput[1]
		}

		err := cmd.callback(&conf, arg)
		if err != nil {
			fmt.Println(err)
		}
	}
}

func cleanInput(text string) []string {
	lowerCaseText := strings.ToLower(text)
	res := strings.Split(lowerCaseText, " ")
	return res
}

type config struct {
	nextUrl       *string
	previousUrl   *string
	pokeApiClient pokeapi.Client
	pokedex       map[string]pokeapi.Pokemon
}

type cliCommand struct {
	name        string
	description string
	callback    func(conf *config, arg string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Display next 20 locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Display previous 20 locations",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Display list of pokemons in area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Tries to catch a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "inspect pokemon from pokedex",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "list all your caught pokemons",
			callback:    commandPokedex,
		},
	}
}
