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
