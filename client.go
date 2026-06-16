package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// FetchSoldListings fetches sold listings from Algolia, up to maxItems.
func FetchSoldListings(maxItems int, category string) ([]Listing, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	var allListings []Listing
	page := 0
	perPage := 100

	for len(allListings) < maxItems {
		body := map[string]interface{}{
			"query":       "",
			"hitsPerPage": perPage,
			"page":        page,
		}
		if category != "" {
			body["filters"] = "category:" + category
		}
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request: %w", err)
		}

		url := fmt.Sprintf("%s/1/indexes/%s/query", AlgoliaBaseURL, AlgoliaIndex)
		req, err := http.NewRequest("POST", url, bytes.NewReader(jsonBody))
		if err != nil {
			return nil, fmt.Errorf("create request: %w", err)
		}
		req.Header.Set("X-Algolia-Application-Id", AlgoliaAppID)
		req.Header.Set("X-Algolia-API-Key", AlgoliaSearchKey)
		req.Header.Set("Content-Type", "application/json")

		var algoliaResp AlgoliaResponse
		maxRetries := 3
		for attempt := 0; attempt < maxRetries; attempt++ {
			resp, err := client.Do(req)
			if err != nil {
				if attempt < maxRetries-1 {
					time.Sleep(time.Duration(1<<uint(attempt)) * time.Second)
					continue
				}
				return nil, fmt.Errorf("algolia request after %d attempts: %w", maxRetries, err)
			}

			if resp.StatusCode != http.StatusOK {
				body, _ := io.ReadAll(resp.Body)
				resp.Body.Close()
				if attempt < maxRetries-1 {
					time.Sleep(time.Duration(1<<uint(attempt)) * time.Second)
					continue
				}
				return nil, fmt.Errorf("algolia returned status %d: %s", resp.StatusCode, string(body))
			}

			if err := json.NewDecoder(resp.Body).Decode(&algoliaResp); err != nil {
				resp.Body.Close()
				if attempt < maxRetries-1 {
					time.Sleep(time.Duration(1<<uint(attempt)) * time.Second)
					continue
				}
				return nil, fmt.Errorf("decode response after %d attempts: %w", maxRetries, err)
			}
			resp.Body.Close()
			break
		}

		for _, hit := range algoliaResp.Hits {
			listing := parseHit(hit)
			allListings = append(allListings, listing)
		}

		fmt.Printf("  Fetched page %d/%d (%d listings so far)\n", page+1, algoliaResp.NbPages, len(allListings))

		page++
		if page >= algoliaResp.NbPages || len(allListings) >= maxItems {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}

	if len(allListings) > maxItems {
		allListings = allListings[:maxItems]
	}
	return allListings, nil
}

// parseHit converts raw Algolia hit to Listing struct.
func parseHit(hit map[string]interface{}) Listing {
	var l Listing
	if v, ok := hit["objectID"].(string); ok {
		l.GrailedID = v
	}
	if v, ok := hit["title"].(string); ok {
		l.Title = v
	}
	if v, ok := hit["designers"].([]interface{}); ok {
		for _, d := range v {
			if obj, ok := d.(map[string]interface{}); ok {
				if name, ok := obj["name"].(string); ok {
					l.Designers = append(l.Designers, name)
				}
			} else if s, ok := d.(string); ok {
				l.Designers = append(l.Designers, s)
			}
		}
	}
	if v, ok := hit["category"].(string); ok {
		l.Category = v
	}
	if v, ok := hit["sold_price"].(float64); ok {
		l.SoldPrice = v
	}
	if v, ok := hit["sold_at"].(string); ok {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			l.SoldAt = t
		}
	}
	if v, ok := hit["size"].(string); ok {
		l.Size = v
	}
	if v, ok := hit["condition"].(string); ok {
		l.Condition = v
	}
	if v, ok := hit["seller_username"].(string); ok {
		l.Seller = v
	} else if user, ok := hit["user"].(map[string]interface{}); ok {
		if v, ok := user["username"].(string); ok {
			l.Seller = v
		}
	}
	if v, ok := hit["listing_url"].(string); ok {
		l.URL = v
	} else if id, ok := hit["objectID"].(string); ok {
		l.URL = "https://www.grailed.com/listings/" + id
	}
	return l
}
