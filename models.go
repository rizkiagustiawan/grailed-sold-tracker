package main

import "time"

// Listing represents a sold Grailed listing.
type Listing struct {
	GrailedID string    `json:"objectID"`
	Title     string    `json:"title"`
	Designers []string  `json:"designers"`
	Category  string    `json:"category"`
	SoldPrice float64   `json:"sold_price"`
	SoldAt    time.Time `json:"sold_at"`
	Size      string    `json:"size"`
	Condition string    `json:"condition"`
	Seller    string    `json:"seller_username"`
	URL       string    `json:"listing_url"`
}

// AlgoliaResponse represents the Algolia search API response.
type AlgoliaResponse struct {
	Hits        []map[string]interface{} `json:"hits"`
	NbHits      int                      `json:"nbHits"`
	NbPages     int                      `json:"nbPages"`
	Page        int                      `json:"page"`
	HitsPerPage int                      `json:"hitsPerPage"`
}
