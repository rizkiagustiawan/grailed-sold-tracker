# Grailed Sold Tracker — Design Spec

## Purpose

CLI tool to track sold listings on Grailed and rank brands by sales volume and revenue over weekly/monthly periods.

## Data Source

Grailed uses Algolia for search. The sold listings index is publicly accessible:

- **Algolia App ID:** `MNRWEFSS2Q`
- **Public Search Key:** `c89dbaddf15fe70e1941a109bf7c2a3d` (search-only, read from `__NEXT_DATA__` on grailed.com)
- **Index:** `Listing_sold_production`
- **Filters:** `sold:true`
- **Sort:** by `sold_at` descending

Each listing record from Algolia contains: `title`, `designers`, `category`, `sold_price`, `sold_at`, `cover_photo`, `listing_url`, `size`, `condition`, `seller_username`.

## Architecture

```
grailed-sold-tracker/
├── main.go              # CLI entry point (cobra or flag-based)
├── config.go            # Algolia config & constants
├── client/
│   └── algolia.go       # Algolia REST client
├── models/
│   └── listing.go       # Data structures
├── store/
│   └── sqlite.go        # SQLite persistence layer
├── analytics/
│   └── brands.go        # Brand ranking queries
├── output/
│   └── terminal.go      # Table rendering
├── go.mod
└── grailed.db           # Auto-created SQLite file
```

## Data Flow

1. CLI invocation → `fetch` command
2. `client/algolia.go` → paginated GET to Algolia REST API (`/1/indexes/Listing_sold_production/query`)
3. Parse response → `models.Listing` structs
4. `store/sqlite.go` → upsert into SQLite (dedup by `grailed_id`)
5. `analytics/brands.go` → SQL query: GROUP BY designers, COUNT, SUM(sold_price), AVG(sold_price)
6. `output/terminal.go` → render table to stdout

## CLI Interface

```
grailed-tracker fetch                    # Fetch sold listings (last 1000)
grailed-tracker fetch --limit=5000       # Fetch more
grailed-tracker brands --period=7        # Top brands last 7 days
grailed-tracker brands --period=30       # Top brands last 30 days
grailed-tracker brands --period=90       # Top brands last 90 days
grailed-tracker brands --limit=20        # Show top 20 (default 15)
```

## SQLite Schema

```sql
CREATE TABLE IF NOT EXISTS listings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    grailed_id TEXT UNIQUE NOT NULL,
    title TEXT,
    designers TEXT,           -- comma-separated brand names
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
```

## Algolia Client Details

REST endpoint: `https://{appId}-dsn.algolia.net/1/indexes/{indexName}/query`

Headers:
- `X-Algolia-Application-Id: MNRWEFSS2Q`
- `X-Algolia-API-Key: c89dbaddf15fe70e1941a109bf7c2a3d`
- `Content-Type: application/json`

Body:
```json
{
  "query": "",
  "filters": "sold:true",
  "hitsPerPage": 100,
  "page": 0
}
```

Pagination: increment `page` until `nbHits` exhausted or `--limit` reached.

## Analytics Query

```sql
SELECT
    designers,
    COUNT(*) as sold_count,
    SUM(sold_price) as total_revenue,
    AVG(sold_price) as avg_price
FROM listings
WHERE sold_at >= datetime('now', '-7 days')
GROUP BY designers
ORDER BY sold_count DESC
LIMIT 15;
```

Note: `designers` field may contain multiple brands (e.g., "Nike, Vintage"). For accurate per-brand counting, split on comma and count each separately. This is handled in Go code, not SQL.

## Terminal Output

```
=== Top 15 Brands — Last 7 Days ===

#   Brand              Sold   Revenue      Avg Price
─── ────────────────── ────── ──────────── ──────────
1   Rick Owens         47     $28,450.00   $605.32
2   Raf Simons         32     $19,200.00   $600.00
3   Nike               128    $15,360.00   $120.00
4   Supreme            89     $13,350.00   $150.00
...
```

## Dependencies

- `github.com/mattn/go-sqlite3` — SQLite driver (CGO required)
- Standard library only for HTTP (`net/http`, `encoding/json`)
- `github.com/olekukonez/tablewriter` — terminal table rendering (optional, can use fmt)

## Rate Limiting

Algolia public search keys have generous limits. Add 100ms delay between pages to be safe.

## Error Handling

- Network errors: retry 3x with exponential backoff
- SQLite errors: fail fast with clear message
- Invalid Algolia response: log and skip record
