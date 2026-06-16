# Grailed Sold Tracker Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** CLI tool that fetches sold listings from Grailed via Algolia API and ranks brands by sales volume/revenue per week/month.

**Architecture:** Go CLI app using Algolia REST API for data, SQLite for persistence, terminal table output for display. Single binary, no external services.

**Tech Stack:** Go, net/http, encoding/json, github.com/mattn/go-sqlite3, github.com/olekukonez/tablewriter

---

## File Structure

```
grailed-sold-tracker/
├── main.go              # CLI entry point, flag parsing, command dispatch
├── config.go            # Algolia app ID, keys, index names
├── client.go            # Algolia REST client (fetch sold listings)
├── models.go            # Listing struct, Algolia response structs
├── store.go             # SQLite CRUD operations
├── analytics.go         # Brand ranking queries (weekly/monthly)
├── output.go            # Terminal table rendering
├── go.mod
├── go.sum
└── grailed.db           # Auto-created at runtime
```

---

### Task 1: Go Module Setup

**Files:**
- Create: `go.mod`

- [ ] **Step 1: Initialize Go module**

```bash
cd /home/awan/Documents/Grailed-sold-tracker
go mod init grailed-sold-tracker
```

- [ ] **Step 2: Install dependencies**

```bash
go get github.com/mattn/go-sqlite3
go get github.com/olekukonez/tablewriter
```

- [ ] **Step 3: Verify go.mod created**

```bash
cat go.mod
```

Expected output should contain `module grailed-sold-tracker` and the two dependencies.

- [ ] **Step 4: Commit**

```bash
git init
git add go.mod go.sum
git commit -m "chore: init go module with dependencies"
```

---

### Task 2: Models

**Files:**
- Create: `models.go`

- [ ] **Step 1: Create models.go with Listing struct and Algolia response types**

```go
package main

import "time"

// Listing represents a sold Grailed listing.
type Listing struct {
	GrailedID   string    `json:"objectID"`
	Title       string    `json:"title"`
	Designers   []string  `json:"designers"`
	Category    string    `json:"category"`
	SoldPrice   float64   `json:"sold_price"`
	SoldAt      time.Time `json:"sold_at"`
	Size        string    `json:"size"`
	Condition   string    `json:"condition"`
	Seller      string    `json:"seller_username"`
	URL         string    `json:"listing_url"`
}

// AlgoliaResponse represents the Algolia search API response.
type AlgoliaResponse struct {
	Hits     []map[string]interface{} `json:"hits"`
	NbHits   int                      `json:"nbHits"`
	NbPages  int                      `json:"nbPages"`
	Page     int                      `json:"page"`
	HitsPerPage int                   `json:"hitsPerPage"`
}
```

- [ ] **Step 2: Verify compilation**

```bash
go build ./...
```

Expected: no errors (will fail on missing main, that's OK for now).

- [ ] **Step 3: Commit**

```bash
git add models.go
git commit -m "feat: add listing and algolia response models"
```

---

### Task 3: Config

**Files:**
- Create: `config.go`

- [ ] **Step 1: Create config.go with Algolia credentials**

```go
package main

const (
	AlgoliaAppID     = "MNRWEFSS2Q"
	AlgoliaSearchKey = "c89dbaddf15fe70e1941a109bf7c2a3d"
	AlgoliaIndex     = "Listing_sold_production"
	AlgoliaBaseURL   = "https://" + AlgoliaAppID + "-dsn.algolia.net"
	DefaultLimit     = 1000
	DefaultPeriod    = 7
	DefaultTopN      = 15
	DBPath           = "grailed.db"
)
```

- [ ] **Step 2: Verify compilation**

```bash
go build ./...
```

- [ ] **Step 3: Commit**

```bash
git add config.go
git commit -m "feat: add algolia config constants"
```

---

### Task 4: Algolia Client

**Files:**
- Create: `client.go`

- [ ] **Step 1: Create client.go with fetch function**

```go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// FetchSoldListings fetches sold listings from Algolia, up to maxItems.
func FetchSoldListings(maxItems int) ([]Listing, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	var allListings []Listing
	page := 0
	perPage := 100

	for len(allListings) < maxItems {
		body := map[string]interface{}{
			"query":      "",
			"filters":    "sold:true",
			"hitsPerPage": perPage,
			"page":       page,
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

		resp, err := client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("algolia request: %w", err)
		}

		var algoliaResp AlgoliaResponse
		if err := json.NewDecoder(resp.Body).Decode(&algoliaResp); err != nil {
			resp.Body.Close()
			return nil, fmt.Errorf("decode response: %w", err)
		}
		resp.Body.Close()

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
			if s, ok := d.(string); ok {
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
	}
	if v, ok := hit["listing_url"].(string); ok {
		l.URL = v
	}
	return l
}
```

- [ ] **Step 2: Verify compilation**

```bash
go build ./...
```

- [ ] **Step 3: Commit**

```bash
git add client.go
git commit -m "feat: add algolia client for fetching sold listings"
```

---

### Task 5: SQLite Store

**Files:**
- Create: `store.go`

- [ ] **Step 1: Create store.go with SQLite operations**

```go
package main

import (
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

// Store wraps SQLite operations.
type Store struct {
	db *sql.DB
}

// NewStore opens/creates the SQLite database.
func NewStore(path string) (*Store, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}
	if err := initSchema(db); err != nil {
		return nil, fmt.Errorf("init schema: %w", err)
	}
	return &Store{db: db}, nil
}

func initSchema(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS listings (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		grailed_id TEXT UNIQUE NOT NULL,
		title TEXT,
		designers TEXT,
		category TEXT,
		sold_price REAL,
		sold_at DATETIME,
		size TEXT,
		condition TEXT,
		seller TEXT,
		url TEXT,
		fetched_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_sold_at ON listings(sold_at);
	`
	_, err := db.Exec(schema)
	return err
}

// UpsertListings inserts or updates listings in SQLite.
func (s *Store) UpsertListings(listings []Listing) (inserted int, err error) {
	stmt, err := s.db.Prepare(`
		INSERT OR REPLACE INTO listings (grailed_id, title, designers, category, sold_price, sold_at, size, condition, seller, url)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return 0, fmt.Errorf("prepare stmt: %w", err)
	}
	defer stmt.Close()

	for _, l := range listings {
		designers := strings.Join(l.Designers, ", ")
		_, err := stmt.Exec(
			l.GrailedID,
			l.Title,
			designers,
			l.Category,
			l.SoldPrice,
			l.SoldAt,
			l.Size,
			l.Condition,
			l.Seller,
			l.URL,
		)
		if err != nil {
			return inserted, fmt.Errorf("insert %s: %w", l.GrailedID, err)
		}
		inserted++
	}
	return inserted, nil
}

// Close closes the database connection.
func (s *Store) Close() error {
	return s.db.Close()
}
```

- [ ] **Step 2: Verify compilation**

```bash
go build ./...
```

- [ ] **Step 3: Commit**

```bash
git add store.go
git commit -m "feat: add sqlite store for listings"
```

---

### Task 6: Analytics

**Files:**
- Create: `analytics.go`

- [ ] **Step 1: Create analytics.go with brand ranking logic**

```go
package main

import (
	"fmt"
	"sort"
	"strings"
)

// BrandStat holds aggregated stats for a brand.
type BrandStat struct {
	Name        string
	SoldCount   int
	TotalRevenue float64
	AvgPrice    float64
}

// TopBrands returns the top N brands by sold count in the given period (days).
func (s *Store) TopBrands(periodDays, limit int) ([]BrandStat, error) {
	query := fmt.Sprintf(`
		SELECT designers, sold_price
		FROM listings
		WHERE sold_at >= datetime('now', '-%d days')
	`, periodDays)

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
			brandMap[b].TotalRevenue += soldPrice
		}
	}

	var stats []BrandStat
	for _, v := range brandMap {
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
```

- [ ] **Step 2: Verify compilation**

```bash
go build ./...
```

- [ ] **Step 3: Commit**

```bash
git add analytics.go
git commit -m "feat: add brand ranking analytics"
```

---

### Task 7: Terminal Output

**Files:**
- Create: `output.go`

- [ ] **Step 1: Create output.go with table rendering**

```go
package main

import (
	"fmt"
	"os"
	"text/tabwriter"
)

// PrintBrandsTable renders brand stats as a formatted table.
func PrintBrandsTable(stats []BrandStat, periodDays int) {
	fmt.Printf("\n=== Top %d Brands — Last %d Days ===\n\n", len(stats), periodDays)

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "#\tBrand\tSold\tRevenue\tAvg Price")
	fmt.Fprintln(w, "---\t------------------\t-----\t----------\t----------")

	for i, s := range stats {
		fmt.Fprintf(w, "%d\t%s\t%d\t$%.2f\t$%.2f\n",
			i+1,
			s.Name,
			s.SoldCount,
			s.TotalRevenue,
			s.AvgPrice,
		)
	}
	w.Flush()
	fmt.Println()
}
```

- [ ] **Step 2: Verify compilation**

```bash
go build ./...
```

- [ ] **Step 3: Commit**

```bash
git add output.go
git commit -m "feat: add terminal table output for brand rankings"
```

---

### Task 8: CLI Entry Point

**Files:**
- Create: `main.go`

- [ ] **Step 1: Create main.go with CLI command dispatch**

```go
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "fetch":
		handleFetch()
	case "brands":
		handleBrands()
	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Usage: grailed-tracker <command> [options]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  fetch                 Fetch sold listings from Grailed")
	fmt.Println("  brands                Show top brands by sales")
	fmt.Println()
	fmt.Println("Options (fetch):")
	fmt.Println("  --limit=N             Max listings to fetch (default 1000)")
	fmt.Println()
	fmt.Println("Options (brands):")
	fmt.Println("  --period=N            Days to look back (default 7)")
	fmt.Println("  --limit=N             Number of brands to show (default 15)")
}

func handleFetch() {
	fs := flag.NewFlagSet("fetch", flag.ExitOnError)
	limit := fs.Int("limit", DefaultLimit, "max listings to fetch")
	fs.Parse(os.Args[2:])

	fmt.Printf("Fetching up to %d sold listings from Grailed...\n", *limit)

	listings, err := FetchSoldListings(*limit)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Fetched %d listings. Storing to database...\n", len(listings))

	store, err := NewStore(DBPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening db: %v\n", err)
		os.Exit(1)
	}
	defer store.Close()

	inserted, err := store.UpsertListings(listings)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error storing: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Done! %d listings stored in %s\n", inserted, DBPath)
}

func handleBrands() {
	fs := flag.NewFlagSet("brands", flag.ExitOnError)
	period := fs.Int("period", DefaultPeriod, "days to look back")
	limit := fs.Int("limit", DefaultTopN, "number of brands to show")
	fs.Parse(os.Args[2:])

	store, err := NewStore(DBPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening db: %v\n", err)
		os.Exit(1)
	}
	defer store.Close()

	stats, err := store.TopBrands(*period, *limit)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error querying: %v\n", err)
		os.Exit(1)
	}

	if len(stats) == 0 {
		fmt.Println("No data found. Run 'grailed-tracker fetch' first.")
		return
	}

	PrintBrandsTable(stats, *period)
}
```

- [ ] **Step 2: Verify full build**

```bash
go build -o grailed-tracker .
```

Expected: binary `grailed-tracker` created.

- [ ] **Step 3: Test help output**

```bash
./grailed-tracker
```

Expected: usage message printed.

- [ ] **Step 4: Commit**

```bash
git add main.go
git commit -m "feat: add CLI entry point with fetch and brands commands"
```

---

### Task 9: Integration Test — Fetch & Display

**Files:**
- None (manual test)

- [ ] **Step 1: Run fetch command**

```bash
./grailed-tracker fetch --limit=100
```

Expected: fetches ~100 sold listings, stores in `grailed.db`.

- [ ] **Step 2: Run brands command (7 days)**

```bash
./grailed-tracker brands --period=7
```

Expected: table showing top brands with sold count, revenue, avg price.

- [ ] **Step 3: Run brands command (30 days)**

```bash
./grailed-tracker brands --period=30
```

Expected: table with 30-day data.

- [ ] **Step 4: Verify SQLite data**

```bash
sqlite3 grailed.db "SELECT COUNT(*) FROM listings;"
sqlite3 grailed.db "SELECT designers, sold_price FROM listings LIMIT 5;"
```

Expected: counts match, data looks correct.

- [ ] **Step 5: Commit final state**

```bash
git add -A
git commit -m "chore: complete grailed sold tracker v1"
```

---

### Task 10: Build & Install

- [ ] **Step 1: Build release binary**

```bash
go build -ldflags="-s -w" -o grailed-tracker .
```

- [ ] **Step 2: (Optional) Install to PATH**

```bash
go install .
```

- [ ] **Step 3: Verify binary works**

```bash
./grailed-tracker fetch --limit=50
./grailed-tracker brands --period=30 --limit=10
```

- [ ] **Step 4: Final commit**

```bash
git add -A
git commit -m "release: grailed sold tracker v1.0"
```
