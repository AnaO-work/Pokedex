package main

import (
	"fmt"
	"os"
	"math/rand"
	

	"github.com/AnaO-work/pokedexcli/internal/pokeapi"
)

const pokemonBaseURL = "https://pokeapi.co/api/v2/pokemon/"

const baseLocationAreaURL = "https://pokeapi.co/api/v2/location-area/"
func commandExit(_ *config, _ []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(_ *config, _ []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	for _, cmd := range getCommandRegistry() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	return nil
}

func commandMap(cfg *config, _ []string) error {
	url := baseLocationAreaURL
	if cfg.Next != nil {
		url = *cfg.Next
	}

	data, err := pokeapi.GetLocationAreas(url)
	if err != nil {
		return err
	}

	cfg.Next = data.Next
	cfg.Previous = data.Previous

	for _, loc := range data.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandMapBack(cfg *config, _ []string) error {
	if cfg.Previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	data, err := pokeapi.GetLocationAreas(*cfg.Previous)
	if err != nil {
		return err
	}

	cfg.Next = data.Next
	cfg.Previous = data.Previous

	for _, loc := range data.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandExplore(_ *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("please provide a location area name")
	}

	area := args[0]
	url := baseLocationAreaURL + area

	fmt.Printf("Exploring %s...\n", area)
	fmt.Println("Found Pokemon:")

	data, err := pokeapi.GetLocationAreaDetails(url)
	if err != nil {
		return err
	}

	for _, encounter := range data.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}

	return nil
}

func commandCatch(cfg *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("please provide a pokemon name")
	}

	name := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", name)

	data, err := pokeapi.GetPokemon(pokemonBaseURL + name)
	if err != nil {
		return err
	}

	catchChance := 100 - data.BaseExperience
	if catchChance < 10 {
		catchChance = 10
	}

	roll := rand.Intn(100)
	if roll > catchChance {
		fmt.Printf("%s escaped!\n", name)
		return nil
	}

	fmt.Printf("%s was caught!\n", name)

	stats := make([]PokemonStat, 0)
	for _, s := range data.Stats {
		stats = append(stats, PokemonStat{
			Name:  s.Stat.Name,
			Value: s.BaseStat,
		})
	}

	types := make([]string, 0)
	for _, t := range data.Types {
		types = append(types, t.Type.Name)
	}

	cfg.Pokedex[name] = Pokemon{
		Name:           data.Name,
		BaseExperience: data.BaseExperience,
		Height:         data.Height,
		Weight:         data.Weight,
		Stats:          stats,
		Types:          types,
	}

	return nil
}


func commandInspect(cfg *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("please provide a pokemon name")
	}

	name := args[0]

	pokemon, ok := cfg.Pokedex[name]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)

	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", stat.Name, stat.Value)
	}

	fmt.Println("Types:")
	for _, t := range pokemon.Types {
		fmt.Printf("  - %s\n", t)
	}

	return nil
}

func commandPokedex(cfg *config, _ []string) error {
	if len(cfg.Pokedex) == 0 {
		fmt.Println("Your Pokedex is empty.")
		return nil
	}

	fmt.Println("Your Pokedex:")
	for name := range cfg.Pokedex {
		fmt.Printf(" - %s\n", name)
	}

	return nil
}
