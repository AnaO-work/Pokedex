package main

type PokemonStat struct {
	Name  string
	Value int
}

type Pokemon struct {
	Name           string
	BaseExperience int
	Height         int
	Weight         int
	Stats          []PokemonStat
	Types          []string
}
