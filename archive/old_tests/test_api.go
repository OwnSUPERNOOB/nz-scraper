package main

import (
	"fmt"
	"log"
	"nz-store-scrape/scrapers"
)

func main() {
	fmt.Println("Testing PakNSave scraper...")
	
	// Auckland coordinates
	lat := -36.8485
	lon := 174.7633
	
	products, err := scrapers.ScrapePakNSave("milk", lat, lon, 5)
	if err != nil {
		log.Fatal(err)
	}
	
	fmt.Printf("\nFound %d products:\n", len(products))
	for i, p := range products {
		fmt.Printf("%d. %s - $%.2f (%s)\n", i+1, p.Name, p.Price, p.Size)
	}
}
