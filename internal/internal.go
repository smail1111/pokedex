package internal

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"github.com/smail1111/pokedex/internal/pokecache"
)

func GetLocationCache(interval time.Duration) func(locationNumber int) (string, error) {
	cache := pokecache.NewCache(interval)

	return func(locationNumber int) (string, error) {
		path := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/?offset=%d", locationNumber)

		if val, ok := cache.Get(path); ok {
			return string(val), nil
		}

		result, er := http.Get(path)
		if er != nil {
			return "", er
		}
		if result.StatusCode > 299 {
			return "", fmt.Errorf("Location areas not found.")
		}

		defer result.Body.Close()

		areas := Endpoint{}
		decoder := json.NewDecoder(result.Body)

		er = decoder.Decode(&areas)
		if er != nil {
			return "", er
		}

		locationsAreas := strings.Builder{}
		for _, result := range areas.Results {
			locationsAreas.Write(fmt.Appendf(nil, "- %s\n", result.Name))
		}

		cache.Add(path, []byte(locationsAreas.String()))
		return locationsAreas.String(), nil
	}
}

func GetPokemonCache(interval time.Duration) func(locationName string) (string, error) {
	cache := pokecache.NewCache(interval)

	return func(locationName string) (string, error) {
		if locationName == "" {
			return "", fmt.Errorf("A location name must be provided for explore.")
		}

		path := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s", locationName)

		if val, ok := cache.Get(path); ok {
			return string(val), nil
		}

		result, er := http.Get(path)
		if er != nil {
			return "", er
		}
		if result.StatusCode > 299 {
			return "", fmt.Errorf("Location not found.")
		}

		defer result.Body.Close()

		area := LocationArea{}
		decoder := json.NewDecoder(result.Body)

		er = decoder.Decode(&area)
		if er != nil {
			return "", er
		}

		pokemon := strings.Builder{}
		for _, encounter := range area.PokemonEncounters {
			pokemon.Write(fmt.Appendf(nil, "- %s\n", encounter.Pokemon.Name))
		}

		cache.Add(path, []byte(pokemon.String()))
		return pokemon.String(), nil
	}
}

func CatchPokemonCache() (func(pokemonName string) (bool, error), *map[string]Pokemon) {
	pokedex := &map[string]Pokemon{}
	cache := map[string]Pokemon{}

	return func(pokemonName string) (bool, error) {
		if pokemonName == "" {
			return false, fmt.Errorf("A Pokemon name mush be provided for catch.")
		}
		path := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s", pokemonName)

		var pokemon Pokemon
		if entry, ok := (*pokedex)[pokemonName]; ok {
			pokemon = entry
		} else if entry, ok := cache[path]; ok {
			pokemon = entry
		} else {
			result, er := http.Get(path)
			if er != nil {
				return false, er
			}
			if result.StatusCode > 299 {
				return false, fmt.Errorf("Pokemon not found.")
			}

			defer result.Body.Close()

			decoder := json.NewDecoder(result.Body)
			er = decoder.Decode(&pokemon)
			if er != nil {
				return false, er
			}
			cache[path] = pokemon
		}

		randi := rand.Intn(100)
		thresh := min(pokemon.BaseExperience/3, 90.0)

		if randi > thresh {
			(*pokedex)[pokemon.Name] = pokemon
			delete(cache, path)
			return true, nil
		} else {
			return false, nil
		}
	}, pokedex
}
