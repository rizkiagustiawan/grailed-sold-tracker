package main

import (
	"fmt"
	"sort"
	"strings"
)

// BrandStat holds aggregated stats for a brand.
type BrandStat struct {
	Name         string
	SoldCount    int
	TotalRevenue float64
	AvgPrice     float64
}

// TopBrands returns the top N brands by sold count in the given period (days).
func (s *Store) TopBrands(periodDays, limit int, category, search string) ([]BrandStat, error) {
	query := fmt.Sprintf(`
		SELECT designers, sold_price
		FROM listings
		WHERE sold_at >= datetime('now', '-%d days')
	`, periodDays)
	if category != "" {
		query += " AND category = '" + category + "'"
	}

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("query brands: %w", err)
	}
	defer rows.Close()

	brandMap := make(map[string]*BrandStat)
	for rows.Next() {
		var designersStr string
		var soldPrice float64
		if err := rows.Scan(&designersStr, &soldPrice); err != nil {
			continue
		}
		brands := strings.Split(designersStr, ", ")
		for _, b := range brands {
			b = strings.TrimSpace(b)
			if b == "" {
				continue
			}
			if _, ok := brandMap[b]; !ok {
				brandMap[b] = &BrandStat{Name: b}
			}
			brandMap[b].SoldCount++
			brandMap[b].TotalRevenue += soldPrice / float64(len(brands))
		}
	}

	var stats []BrandStat
	searchLower := strings.ToLower(search)
	for _, v := range brandMap {
		if search != "" && !strings.Contains(strings.ToLower(v.Name), searchLower) {
			continue
		}
		if v.SoldCount > 0 {
			v.AvgPrice = v.TotalRevenue / float64(v.SoldCount)
		}
		stats = append(stats, *v)
	}

	sort.Slice(stats, func(i, j int) bool {
		return stats[i].SoldCount > stats[j].SoldCount
	})

	if len(stats) > limit {
		stats = stats[:limit]
	}
	return stats, nil
}
