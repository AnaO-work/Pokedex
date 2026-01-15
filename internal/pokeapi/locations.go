package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/AnaO-work/pokedexcli/internal/pokecache"
)

var cache = pokecache.NewCache(5 * time.Second)

type LocationAreaResponse struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func GetLocationAreas(url string) (LocationAreaResponse, error) {
	if data, ok := cache.Get(url); ok {
		fmt.Println("(cache hit)")
		var resp LocationAreaResponse
		err := json.Unmarshal(data, &resp)
		return resp, err
	}

	fmt.Println("(cache miss)")

	res, err := http.Get(url)
	if err != nil {
		return LocationAreaResponse{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationAreaResponse{}, err
	}

	cache.Add(url, body)

	var parsed LocationAreaResponse
	err = json.Unmarshal(body, &parsed)
	if err != nil {
		return LocationAreaResponse{}, err
	}

	return parsed, nil
}
