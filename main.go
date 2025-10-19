package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"go-async-travel/api"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <location name>")
		return
	}

	query := os.Args[1]
	ctx := context.Background()

	location, err := api.Geocode(ctx, query)
	if err != nil {
		log.Fatalf("Geocoding error: %v", err)
	}

	fmt.Printf("Found location: %s (lat: %.4f, lon: %.4f)\n", location.Name, location.Lat, location.Lon)



	result, err := api.FetchCombinedInfo(location.Lat, location.Lon)
	if err != nil {
		log.Fatalf("Error fetching data: %v", err)
	}


	fmt.Printf("\nWeather in %s: %.1f°C, %s\n", location.Name, result.Weather.Temp, result.Weather.Description)
	fmt.Println("\nTop interesting places:")

	for _, p := range result.Places {
		fmt.Printf("- %s: %s\n", p.Name, p.Description)
	}
}