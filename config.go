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

var Categories = []string{
	"tops",
	"bottoms",
	"outerwear",
	"footwear",
	"accessories",
	"tailoring",
}
