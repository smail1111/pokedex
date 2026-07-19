package main

import (
	"fmt"
	"os"
	"time"

	"github.com/smail1111/pokedex/internal"
)

type command struct {
	action      func(string) error
	name        string
	description string
	index       int
}

var GetLocations = internal.GetLocationCache(time.Minute)
var GetPokemon = internal.GetPokemonCache(time.Minute)
var CatchPokemon, Pokedex = internal.CatchPokemonCache()
var currentLocation = -20

func exitAction(string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func helpAction(string) error {
	fmt.Print("\nWelcome to the Pokedex!\n")
	fmt.Print("Usage:\n\n")

	commandList := make([]string, len(getCommands()))
	for _, command := range getCommands() {
		commandList[command.index] = fmt.Sprintf("%s -> %s", command.name, command.description)
	}
	for _, command := range commandList {
		fmt.Println(command)
	}

	fmt.Println()
	return nil
}

func mapAction(string) error {
	fmt.Print("Moving forward on map...\n\n")
	currentLocation += 20
	locations, er := GetLocations(currentLocation)
	if er != nil {
		return er
	} else {
		fmt.Println(locations)
		return nil
	}
}

func mapbAction(string) error {
	if currentLocation < 20 {
		fmt.Println("You cannot move back.")
		return nil
	} else {
		fmt.Print("Moving back on map...\n\n")
		currentLocation -= 20
		locations, er := GetLocations(currentLocation)
		if er != nil {
			return er
		} else {
			fmt.Println(locations)
			return nil
		}
	}
}

func exploreAction(locationName string) error {
	fmt.Printf("\nExploring %s...\n", locationName)
	fmt.Println("Found Pokemon:")
	pokemon, er := GetPokemon(locationName)
	if er != nil {
		return er
	} else {
		fmt.Println(pokemon)
		return nil
	}
}

func catchAction(pokemonName string) error {
	fmt.Printf("\nThrowing a Pokeball at %s...\n", pokemonName)
	caught, er := CatchPokemon(pokemonName)
	if er != nil {
		return er
	}
	if caught {
		fmt.Printf("%s was caught!\n\n", pokemonName)
		fmt.Printf("You may use inspect to inspect the Pokemon\n")
	} else {
		fmt.Printf("%s escaped!\n", pokemonName)
	}
	return nil
}

func inspectAction(pokemonName string) error {
	pokemon, ok := (*Pokedex)[pokemonName]
	if !ok {
		return fmt.Errorf("You have not caught %s.", pokemonName)
	} else {
		fmt.Printf("Inspecting %s...\n", pokemonName)
		fmt.Println()
		fmt.Printf("Base Experience -> %d\n", pokemon.BaseExperience)
		fmt.Printf("Height -> %d\n", pokemon.Height)
		fmt.Printf("Weight -> %d\n", pokemon.Weight)
		fmt.Println("Stats ->")
		for _, Stat := range pokemon.Stats {
			fmt.Printf("	- %s : %d\n", Stat.Stat.Name, Stat.BaseStat)
		}
		fmt.Println("Types ->")
		for _, Type := range pokemon.Types {
			fmt.Printf("	- %s\n", Type.Type.Name)
		}
	}
	return nil
}

func pokedexAction(string) error {
	fmt.Println("Pokedex ->")
	for pokemon := range *Pokedex {
		fmt.Printf("	- %s\n", pokemon)
	}
	return nil
}

func getCommands() map[string]command {
	return map[string]command{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex.",
			action:      exitAction,
			index:       0,
		},

		"help": {
			name:        "help",
			description: "Displays a help message.",
			action:      helpAction,
			index:       1,
		},

		"map": {
			name:        "map",
			description: "Displays the names of the next 20 Pokemon location areas.",
			action:      mapAction,
			index:       2,
		},

		"mapb": {
			name:        "mapb",
			description: "Displays the names of the previous 20 Pokemon location areas.",
			action:      mapbAction,
			index:       3,
		},

		"explore": {
			name:        "explore",
			description: "Displays the names of all of the pokemon in a location area.",
			action:      exploreAction,
			index:       4,
		},

		"catch": {
			name:        "catch",
			description: "Throws a Pokeball at a Pokemon.",
			action:      catchAction,
			index:       5,
		},

		"inspect": {
			name:        "inspect",
			description: "Inspects a Pokemon in your Pokedex.",
			action:      inspectAction,
			index:       6,
		},

		"pokedex": {
			name:        "pokedex",
			description: "Shows all of the Pokemon in your Pokedex",
			action:      pokedexAction,
			index:       7,
		},
	}
}
