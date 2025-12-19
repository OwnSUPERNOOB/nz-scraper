package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"nz-store-scrape/internal/comparison"
	"nz-store-scrape/internal/exporter"
	"nz-store-scrape/internal/models"
	"nz-store-scrape/internal/scraper"
	"nz-store-scrape/internal/utils"
)

const (
	defaultPageDelay        = 7 * time.Second
	defaultWoolworthsURLs   = "woolworths_urls.txt"
	defaultPaknsaveURLs     = "paknsave_urls.txt"
)

func main() {
	// Command-line flags
	headless := flag.Bool("headless", true, "Run browser in headless mode")
	woolworthsFile := flag.String("woolworths", defaultWoolworthsURLs, "Woolworths URLs file")
	paknsaveFile := flag.String("paknsave", defaultPaknsaveURLs, "Pak'n Save URLs file")
	outputFile := flag.String("output", "price_comparison", "Output filename (without extension)")
	pageDelay := flag.Duration("delay", defaultPageDelay, "Delay between page loads")
	topDeals := flag.Int("top", 20, "Number of top deals to display")
	format := flag.String("format", "both", "Output format: json, csv, or both")

	flag.Parse()

	startTime := time.Now()
	ctx := context.Background()

	utils.Log(utils.ColorYellow, "╔═══════════════════════════════════════════════════╗")
	utils.Log(utils.ColorYellow, "║   NZ Supermarket Price Comparison Tool           ║")
	utils.Log(utils.ColorYellow, "║   Woolworths vs Pak'n Save                        ║")
	utils.Log(utils.ColorYellow, "╚═══════════════════════════════════════════════════╝")
	utils.Log(utils.ColorYellow, "")

	// Load Woolworths URLs
	utils.Log(utils.ColorCyan, "Loading Woolworths URLs...")
	woolworthsURLs, err := utils.ReadURLsFromFile(*woolworthsFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading Woolworths URLs: %v\n", err)
		fmt.Println("Tip: Create woolworths_urls.txt with category URLs")
		os.Exit(1)
	}
	utils.Log(utils.ColorGreen, fmt.Sprintf("✓ Loaded %d Woolworths URLs", len(woolworthsURLs)))

	// Load Pak'n Save URLs
	utils.Log(utils.ColorCyan, "Loading Pak'n Save URLs...")
	paknsaveURLs, err := utils.ReadURLsFromFile(*paknsaveFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Note: Pak'n Save URLs file not found, using Woolworths only\n")
		paknsaveURLs = []models.CategorisedURL{}
	} else {
		utils.Log(utils.ColorGreen, fmt.Sprintf("✓ Loaded %d Pak'n Save URLs", len(paknsaveURLs)))
	}

	// Create unified scraper
	us, err := scraper.NewUnifiedScraper(*headless, *pageDelay)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating scraper: %v\n", err)
		os.Exit(1)
	}

	// Start browser
	if err := us.Start(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error starting browser: %v\n", err)
		os.Exit(1)
	}
	defer us.Close()

	// Scrape Woolworths
	utils.Log(utils.ColorYellow, "\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	utils.Log(utils.ColorYellow, "  SCRAPING WOOLWORTHS")
	utils.Log(utils.ColorYellow, "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	
	woolworthsProducts, err := us.ScrapeStore(ctx, scraper.StoreWoolworths, woolworthsURLs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error scraping Woolworths: %v\n", err)
		os.Exit(1)
	}
	utils.Log(utils.ColorGreen, fmt.Sprintf("\n✓ Scraped %d Woolworths products", len(woolworthsProducts)))

	// Scrape Pak'n Save (if URLs provided)
	var paknsaveProducts []models.Product
	if len(paknsaveURLs) > 0 {
		utils.Log(utils.ColorYellow, "\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
		utils.Log(utils.ColorYellow, "  SCRAPING PAK'N SAVE")
		utils.Log(utils.ColorYellow, "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
		
		paknsaveProducts, err = us.ScrapeStore(ctx, scraper.StorePaknsave, paknsaveURLs)
		if err != nil {
			utils.LogError(fmt.Sprintf("Note: %v", err))
			paknsaveProducts = []models.Product{}
		} else {
			utils.Log(utils.ColorGreen, fmt.Sprintf("\n✓ Scraped %d Pak'n Save products", len(paknsaveProducts)))
		}
	}

	// Compare prices
	utils.Log(utils.ColorYellow, "\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	utils.Log(utils.ColorYellow, "  COMPARING PRICES")
	utils.Log(utils.ColorYellow, "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	
	comparisons, stats := comparison.CompareProducts(woolworthsProducts, paknsaveProducts)

	// Display statistics
	utils.Log(utils.ColorCyan, "\n📊 Comparison Statistics:")
	utils.Log(utils.ColorWhite, fmt.Sprintf("   Total Products Compared: %d", stats.TotalProducts))
	utils.Log(utils.ColorGreen, fmt.Sprintf("   Woolworths Cheaper: %d (Total Savings: $%.2f)",
		stats.WoolworthsCheaper, stats.TotalSavingsWoolworths))
	utils.Log(utils.ColorBlue, fmt.Sprintf("   Pak'n Save Cheaper: %d (Total Savings: $%.2f)",
		stats.PaknsaveCheaper, stats.TotalSavingsPaknsave))
	utils.Log(utils.ColorGrey, fmt.Sprintf("   Same Price: %d", stats.SamePrice))
	utils.Log(utils.ColorYellow, fmt.Sprintf("   Woolworths Only: %d", stats.WoolworthsOnly))
	utils.Log(utils.ColorYellow, fmt.Sprintf("   Pak'n Save Only: %d", stats.PaknsaveOnly))

	// Show top deals
	if *topDeals > 0 {
		utils.Log(utils.ColorYellow, fmt.Sprintf("\n🔥 Top %d Best Deals (Biggest Price Differences):", *topDeals))
		utils.Log(utils.ColorYellow, "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
		utils.Log(utils.ColorGrey, fmt.Sprintf("%-50s | %-12s | %-12s | %-15s | %s",
			"Product", "Woolworths", "Pak'n Save", "Cheaper", "Saving"))
		utils.Log(utils.ColorYellow, "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

		topDealsList := comparison.FindBestDeals(comparisons, *topDeals)
		for _, deal := range topDealsList {
			wPrice := "-"
			pPrice := "-"
			
			if deal.WoolworthsPrice != nil {
				wPrice = fmt.Sprintf("$%.2f", deal.WoolworthsPrice.CurrentPrice)
			}
			if deal.PaknsavePrice != nil {
				pPrice = fmt.Sprintf("$%.2f", deal.PaknsavePrice.CurrentPrice)
			}

			color := utils.ColorGreen
			if deal.CheaperStore == "Pak'n Save" {
				color = utils.ColorBlue
			}

			utils.Log(color, fmt.Sprintf("%-50s | %-12s | %-12s | %-15s | $%.2f (%.1f%%)",
				truncate(deal.ProductName, 50),
				wPrice,
				pPrice,
				deal.CheaperStore,
				abs(deal.PriceDifference),
				deal.PercentageSaving))
		}
	}

	// Export results
	utils.Log(utils.ColorYellow, "\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	utils.Log(utils.ColorYellow, "  EXPORTING RESULTS")
	utils.Log(utils.ColorYellow, "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	if *format == "json" || *format == "both" {
		jsonFile := *outputFile + ".json"
		if err := exporter.ExportComparisonsToJSON(comparisons, stats, jsonFile); err != nil {
			utils.LogError(fmt.Sprintf("Failed to export JSON: %v", err))
		} else {
			utils.Log(utils.ColorGreen, fmt.Sprintf("✓ Exported to: %s", jsonFile))
		}
	}

	if *format == "csv" || *format == "both" {
		csvFile := *outputFile + ".csv"
		if err := exporter.ExportComparisonsToCSV(comparisons, csvFile); err != nil {
			utils.LogError(fmt.Sprintf("Failed to export CSV: %v", err))
		} else {
			utils.Log(utils.ColorGreen, fmt.Sprintf("✓ Exported to: %s", csvFile))
		}
	}

	// Summary
	utils.Log(utils.ColorGreen, "\n╔═══════════════════════════════════════════════════╗")
	utils.Log(utils.ColorGreen, "║            ✓ COMPARISON COMPLETE                  ║")
	utils.Log(utils.ColorGreen, "╚═══════════════════════════════════════════════════╝")
	utils.Log(utils.ColorCyan, fmt.Sprintf("Total Time: %s", utils.GetTimeElapsed(startTime)))
	
	// Shopping recommendation
	if stats.WoolworthsCheaper > stats.PaknsaveCheaper {
		utils.Log(utils.ColorGreen, "\n💰 Recommendation: Shop at Woolworths for better overall value!")
	} else if stats.PaknsaveCheaper > stats.WoolworthsCheaper {
		utils.Log(utils.ColorBlue, "\n💰 Recommendation: Shop at Pak'n Save for better overall value!")
	} else {
		utils.Log(utils.ColorYellow, "\n💰 Recommendation: Prices are similar, choose based on convenience!")
	}
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
