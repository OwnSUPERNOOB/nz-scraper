package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"nz-store-scrape/internal/exporter"
	"nz-store-scrape/internal/models"
	"nz-store-scrape/internal/scraper"
	"nz-store-scrape/internal/utils"
)

const (
	defaultPageDelay = 7 * time.Second
	defaultURLsFile  = "urls.txt"
)

func main() {
	// Command-line flags
	headless := flag.Bool("headless", true, "Run browser in headless mode")
	urlsFile := flag.String("urls", defaultURLsFile, "Path to URLs file")
	outputFormat := flag.String("output", "both", "Output format: json, csv, both, or none")
	outputFile := flag.String("file", "woolworths_products", "Output filename (without extension)")
	pageDelay := flag.Duration("delay", defaultPageDelay, "Delay between page loads")
	singleURL := flag.String("url", "", "Scrape a single URL instead of file")

	flag.Parse()

	startTime := time.Now()
	ctx := context.Background()

	utils.Log(utils.ColorYellow, "=== Woolworths NZ Scraper ===")
	utils.Log(utils.ColorYellow, fmt.Sprintf("Based on Jason-nzd/countdown-scraper"))
	utils.Log(utils.ColorYellow, "")

	// Load URLs
	var urls []models.CategorisedURL
	var err error

	if *singleURL != "" {
		// Parse single URL
		utils.Log(utils.ColorYellow, fmt.Sprintf("Scraping single URL: %s", *singleURL))
		urls = utils.ParseAndCategoriseURL(*singleURL)
		if len(urls) == 0 {
			fmt.Fprintf(os.Stderr, "Error: Failed to parse URL: %s\n", *singleURL)
			os.Exit(1)
		}
	} else {
		// Load from file
		utils.Log(utils.ColorYellow, fmt.Sprintf("Loading URLs from: %s", *urlsFile))
		urls, err = utils.ReadURLsFromFile(*urlsFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading URLs file: %v\n", err)
			os.Exit(1)
		}
	}

	if len(urls) == 0 {
		fmt.Fprintf(os.Stderr, "Error: No URLs to scrape\n")
		os.Exit(1)
	}

	utils.Log(utils.ColorGreen, fmt.Sprintf("Loaded %d URLs to scrape", len(urls)))

	// Create scraper
	ws, err := scraper.NewWoolworthsScraper(*headless, *pageDelay)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating scraper: %v\n", err)
		os.Exit(1)
	}

	// Start browser
	if err := ws.Start(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error starting browser: %v\n", err)
		os.Exit(1)
	}
	defer ws.Close()

	// Scrape URLs
	products, err := ws.ScrapeURLs(ctx, urls)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error scraping: %v\n", err)
		os.Exit(1)
	}

	// Display results
	utils.Log(utils.ColorGreen, "\n=== Scraping Complete ===")
	utils.Log(utils.ColorGreen, fmt.Sprintf("Total products scraped: %d", len(products)))
	utils.Log(utils.ColorGreen, fmt.Sprintf("Time elapsed: %s", utils.GetTimeElapsed(startTime)))

	if len(products) > 0 {
		utils.Log(utils.ColorYellow, "\n=== Sample Products ===")
		utils.LogTableHeader()
		for i, p := range products {
			utils.LogProduct(p)
			if i >= 19 { // Show first 20 products
				break
			}
		}
		if len(products) > 20 {
			utils.Log(utils.ColorGrey, fmt.Sprintf("... and %d more products", len(products)-20))
		}
	}

	// Export data
	if *outputFormat != "none" && len(products) > 0 {
		utils.Log(utils.ColorYellow, "\n=== Exporting Data ===")

		if *outputFormat == "json" || *outputFormat == "both" {
			jsonFile := *outputFile + ".json"
			if err := exporter.ExportToJSON(products, jsonFile); err != nil {
				utils.LogError(fmt.Sprintf("Failed to export JSON: %v", err))
			} else {
				utils.Log(utils.ColorGreen, fmt.Sprintf("✓ Exported to: %s", jsonFile))
			}
		}

		if *outputFormat == "csv" || *outputFormat == "both" {
			csvFile := *outputFile + ".csv"
			if err := exporter.ExportToCSV(products, csvFile); err != nil {
				utils.LogError(fmt.Sprintf("Failed to export CSV: %v", err))
			} else {
				utils.Log(utils.ColorGreen, fmt.Sprintf("✓ Exported to: %s", csvFile))
			}
		}
	}

	utils.Log(utils.ColorGreen, "\n✓ All done!")
}
