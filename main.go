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
	case "fetch-all":
		handleFetchAll()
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
	fmt.Println("  fetch-all             Fetch all categories (max 1000/category)")
	fmt.Println("  brands                Show top brands by sales")
	fmt.Println()
	fmt.Println("Options (fetch):")
	fmt.Println("  --limit=N             Max listings to fetch (default 1000)")
	fmt.Println("  --category=STRING     Filter by category (e.g., outerwear, footwear)")
	fmt.Println()
	fmt.Println("Options (brands):")
	fmt.Println("  --period=N            Days to look back (default 7)")
	fmt.Println("  --limit=N             Number of brands to show (default 15)")
	fmt.Println("  --category=STRING     Filter by category")
	fmt.Println("  --search=STRING       Filter brands by name")
}

func handleFetch() {
	fs := flag.NewFlagSet("fetch", flag.ExitOnError)
	limit := fs.Int("limit", DefaultLimit, "max listings to fetch")
	category := fs.String("category", "", "filter by category")
	fs.Parse(os.Args[2:])

	fmt.Printf("Fetching up to %d sold listings from Grailed...\n", *limit)

	listings, err := FetchSoldListings(*limit, *category)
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

func handleFetchAll() {
	fs := flag.NewFlagSet("fetch-all", flag.ExitOnError)
	limit := fs.Int("limit", DefaultLimit, "max listings per category")
	fs.Parse(os.Args[2:])

	store, err := NewStore(DBPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening db: %v\n", err)
		os.Exit(1)
	}
	defer store.Close()

	totalInserted := 0
	for _, cat := range Categories {
		fmt.Printf("\n--- Fetching %s ---\n", cat)
		listings, err := FetchSoldListings(*limit, cat)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  Error fetching %s: %v\n", cat, err)
			continue
		}
		inserted, err := store.UpsertListings(listings)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  Error storing %s: %v\n", cat, err)
			continue
		}
		fmt.Printf("  %s: %d listings stored\n", cat, inserted)
		totalInserted += inserted
	}

	fmt.Printf("\nDone! Total %d listings stored in %s\n", totalInserted, DBPath)
}

func handleBrands() {
	fs := flag.NewFlagSet("brands", flag.ExitOnError)
	period := fs.Int("period", DefaultPeriod, "days to look back")
	limit := fs.Int("limit", DefaultTopN, "number of brands to show")
	category := fs.String("category", "", "filter by category")
	search := fs.String("search", "", "filter brands by name")
	fs.Parse(os.Args[2:])

	store, err := NewStore(DBPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening db: %v\n", err)
		os.Exit(1)
	}
	defer store.Close()

	stats, err := store.TopBrands(*period, *limit, *category, *search)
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
