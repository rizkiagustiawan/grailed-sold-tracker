# Grailed Sold Tracker

CLI tool to track sold listings on [Grailed](https://www.grailed.com) and rank brands by sales volume and revenue.

## Install

```bash
go build -o grailed-tracker .
```

Requires CGO (for SQLite). On Ubuntu/Debian:

```bash
sudo apt install gcc
```

## Usage

```bash
# Fetch sold listings (single category)
./grailed-tracker fetch --limit=1000

# Fetch all categories (6000 listings)
./grailed-tracker fetch-all

# Top brands by sales
./grailed-tracker brands --period=7
./grailed-tracker brands --period=30 --limit=20

# Filter by category or brand name
./grailed-tracker brands --category=outerwear --search=Rick
```

## Commands

| Command | Description |
|---------|-------------|
| `fetch` | Fetch sold listings from Grailed (default 1000) |
| `fetch-all` | Fetch all categories (tops, bottoms, outerwear, footwear, accessories, tailoring) |
| `brands` | Show top brands ranked by sold count |

## Options

**fetch / fetch-all:**
- `--limit=N` — Max listings per category (default 1000)

**brands:**
- `--period=N` — Days to look back (default 7)
- `--limit=N` — Number of brands to show (default 15)
- `--category=STRING` — Filter by category
- `--search=STRING` — Filter brands by name (case-insensitive)

## Example Output

```
=== Top 10 Brands — Last 7 Days ===

#    Brand                Sold   Revenue     Avg Price
---  ------------------   -----  ----------  ----------
1    Supreme              272    $28435.00   $104.54
2    Vintage              243    $15410.33   $63.42
3    Nike                 188    $18041.67   $95.97
4    Rick Owens           184    $87652.00   $476.37
5    Balenciaga           154    $54898.33   $356.48
6    Chrome Hearts        138    $151853.00  $1100.38
7    Adidas               101    $7758.50    $76.82
8    Maison Margiela      95     $33020.50   $347.58
9    Saint Laurent Paris  91     $33166.00   $364.46
10   Jordan Brand         83     $10368.17   $124.92
```

## Data Source

Uses Grailed's public Algolia search index (`Listing_sold_production`) to fetch sold listings. Data is stored locally in SQLite (`grailed.db`).

## Tech Stack

- Go
- SQLite (via `github.com/mattn/go-sqlite3`)
- Algolia REST API
