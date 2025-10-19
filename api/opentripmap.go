package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"

	"golang.org/x/sync/errgroup"
)

type Place struct {
	Name        string
	Description string
}

type CombinedResult struct {
	Weather *WeatherInfo
	Places  []Place
}

var wikiClient = &http.Client{}

func FetchCombinedInfo(lat, lon float64) (*CombinedResult, error) {
	var weather *WeatherInfo
	var places []Place
	var weatherErr, placesErr error
	var wg sync.WaitGroup

	wg.Add(2)

	go func() {
		defer wg.Done()
		weather, weatherErr = GetWeather(lat, lon)
	}()

	go func() {
		defer wg.Done()
		places, placesErr = getPlacesWithDescriptions(lat, lon)
	}()

	wg.Wait()

	if weatherErr != nil {
		return nil, fmt.Errorf("weather error: %w", weatherErr)
	}
	if placesErr != nil {
		return nil, fmt.Errorf("places error: %w", placesErr)
	}

	return &CombinedResult{Weather: weather, Places: places}, nil
}

func getPlacesWithDescriptions(lat, lon float64) ([]Place, error) {
	url := fmt.Sprintf("https://en.wikipedia.org/w/api.php?action=query&list=geosearch&gsradius=1000&gscoord=%.4f|%.4f&gslimit=5&format=json", lat, lon)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "TouristApp/1.0 (https://myapp.com; contact@myapp.com)")

	resp, err := wikiClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Wikipedia API returned status %d: %s", resp.StatusCode, string(body))
	}

	var data struct {
		Query struct {
			Geosearch []struct {
				PageID int    `json:"pageid"`
				Title  string `json:"title"`
			} `json:"geosearch"`
		} `json:"query"`
	}
	
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}

	var mu sync.Mutex
	var places []Place
	var g errgroup.Group

	for _, p := range data.Query.Geosearch {
		p := p
		g.Go(func() error {
			desc, err := getWikiExtract(p.PageID)
			if err != nil {
				return err
			}
			mu.Lock()
			places = append(places, Place{Name: p.Title, Description: desc})
			mu.Unlock()
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	return places, nil
}

func getWikiExtract(pageID int) (string, error) {
	url := fmt.Sprintf("https://en.wikipedia.org/w/api.php?action=query&pageids=%d&prop=extracts&exintro&explaintext&format=json", pageID)
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}

	// Устанавливаем User-Agent header
	req.Header.Set("User-Agent", "TouristApp/1.0 (https://myapp.com; contact@myapp.com)")

	resp, err := wikiClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Wikipedia API returned status %d: %s", resp.StatusCode, string(body))
	}

	var data struct {
		Query struct {
			Pages map[string]struct {
				Extract string `json:"extract"`
			} `json:"pages"`
		} `json:"query"`
	}
	
	if err := json.Unmarshal(body, &data); err != nil {
		return "", err
	}

	for _, page := range data.Query.Pages {
		return page.Extract, nil
	}
	return "", nil
}