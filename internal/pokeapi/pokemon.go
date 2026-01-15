package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

type PokemonResponse struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}


func GetPokemon(url string) (PokemonResponse, error) {
	if data, ok := cache.Get(url); ok {
		var parsed PokemonResponse
		err := json.Unmarshal(data, &parsed)
		return parsed, err
	}

	res, err := http.Get(url)
	if err != nil {
		return PokemonResponse{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return PokemonResponse{}, err
	}

	cache.Add(url, body)

	var parsed PokemonResponse
	err = json.Unmarshal(body, &parsed)
	if err != nil {
		return PokemonResponse{}, err
	}

	return parsed, nil
}
