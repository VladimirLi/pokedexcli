package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func startRepl() {
	supportedCommands := getCommands()
	conf := config{
		nextUrl:     "https://pokeapi.co/api/v2/location-area/?limit=20&offset=0",
		previousUrl: "https://pokeapi.co/api/v2/location-area/?limit=20&offset=-20",
	}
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
		err := cmd.callback(&conf)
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
	nextUrl     string
	previousUrl string
}

type cliCommand struct {
	name        string
	description string
	callback    func(conf *config) error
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
	}
}
