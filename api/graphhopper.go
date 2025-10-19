package api

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type GeocodeResult struct {
	Name string
	Lat  float64
	Lon  float64
}

func Geocode(ctx context.Context, query string) (*GeocodeResult, error) {
	if err := godotenv.Load(".env"); err!= nil{
		return nil, fmt.Errorf("error enabling .env file")
	}
	graphhopperKey := os.Getenv("GRAPHHOPPER_API_KEY")
	if graphhopperKey == "" {
		return nil, fmt.Errorf("GRAPHHOPPER_API_KEY environment variable is not set")
	}
	url := fmt.Sprintf("https://graphhopper.com/api/1/geocode?q=%s&key=%s", query, graphhopperKey)
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var data struct {
		Hits []struct {
			Name string  `json:"name"`
			Point struct {
				Lat float64 `json:"lat"`
				Lon float64 `json:"lng"`
			} `json:"point"`
		} `json:"hits"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}
	if len(data.Hits) == 0 {
		return nil, fmt.Errorf("no results found for %s", query)
	}

	fmt.Printf("Found %d results for '%s':\n", len(data.Hits), query)
	for i, hit := range data.Hits {
		location := hit.Name
		fmt.Printf("%d. %s (%.6f, %.6f)\n", i+1, location, hit.Point.Lat, hit.Point.Lon)
	}

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("Select a location (number) or 'q' to quit: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if strings.ToLower(input) == "q" {
			return nil, fmt.Errorf("user cancelled selection")
		}

		choice, err := strconv.Atoi(input)
		if err != nil || choice < 1 || choice > len(data.Hits) {
			fmt.Printf("Please enter a number between 1 and %d\n", len(data.Hits))
			continue
		}

		hit := data.Hits[choice-1]
		return &GeocodeResult{Name: hit.Name, Lat: hit.Point.Lat, Lon: hit.Point.Lon}, nil
	}
}