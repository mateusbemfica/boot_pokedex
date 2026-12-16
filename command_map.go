package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type location struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func commandMap(cfg *config) error {
	url := "https://pokeapi.co/api/v2/location-area/"
	if cfg.nextLocationsURL != "" {
		url = cfg.nextLocationsURL
	}
	res, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	data, err := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode > 299 {
		log.Fatalf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, data)
	}
	if err != nil {
		log.Fatal(err)
	}
	var x location
	if err := json.Unmarshal(data, &x); err != nil {
		return err
	}
	for _, loc := range x.Results {
		fmt.Println(loc.Name)
	}
	cfg.nextLocationsURL = x.Next
	cfg.previousLocationsURL = x.Previous

	return nil
}

func commandMapb(cfg *config) error {
	url := "https://pokeapi.co/api/v2/location-area/"
	if cfg.nextLocationsURL != "" {
		url = cfg.previousLocationsURL
	}
	res, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	data, err := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode > 299 {
		log.Fatalf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, data)
	}
	if err != nil {
		log.Fatal(err)
	}
	var x location
	if err := json.Unmarshal(data, &x); err != nil {
		return err
	}
	for _, loc := range x.Results {
		fmt.Println(loc.Name)
	}
	cfg.nextLocationsURL = x.Next
	cfg.previousLocationsURL = x.Previous

	return nil
}
