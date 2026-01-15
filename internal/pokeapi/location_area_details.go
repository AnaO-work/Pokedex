package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

type LocationAreaDetails struct {
	Name              string `json:"name"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func GetLocationAreaDetails(url string) (LocationAreaDetails, error) {
	if data, ok := cache.Get(url); ok {
		var parsed LocationAreaDetails
		err := json.Unmarshal(data, &parsed)
		return parsed, err
	}

	res, err := http.Get(url)
	if err != nil {
		return LocationAreaDetails{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationAreaDetails{}, err
	}

	cache.Add(url, body)

	var parsed LocationAreaDetails
	err = json.Unmarshal(body, &parsed)
	if err != nil {
		return LocationAreaDetails{}, err
	}

	return parsed, nil
}
