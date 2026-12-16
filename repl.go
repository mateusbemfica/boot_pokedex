package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type config struct {
	nextLocationsURL     string
	previousLocationsURL string
}

func cleanInput(text string) []string {
	s := strings.ToLower(text)
	return strings.Fields(s)
}

func startRepl(cfg *config) {
	reader := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		reader.Scan()

		words := cleanInput(reader.Text())
		if len(words) == 0 {
			continue
		}

		x := map[string]cliCommand{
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
				description: "Displays areas of the game",
				callback:    commandMap,
			},
			"mapb": {
				name:        "mapb",
				description: "Returns to previous maps page",
				callback:    commandMapb,
			},
		}

		commandName := words[0]
		if h, ok := x[commandName]; ok {
			err := h.callback(cfg)
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
