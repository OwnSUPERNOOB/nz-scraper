package exporter

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"nz-store-scrape/internal/comparison"
)

// ExportComparisonsToJSON exports price comparisons to JSON
func ExportComparisonsToJSON(comparisons []comparison.PriceComparison, stats comparison.ComparisonStats, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create JSON file: %w", err)
	}
	defer file.Close()

	output := map[string]interface{}{
		"generatedAt":  time.Now().Format(time.RFC3339),
		"statistics":   stats,
		"comparisons": comparisons,
	}

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(output); err != nil {
		return fmt.Errorf("failed to encode JSON: %w", err)
	}

	return nil
}

// ExportComparisonsToCSV exports price comparisons to CSV
func ExportComparisonsToCSV(comparisons []comparison.PriceComparison, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create CSV file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{
		"Product Name",
		"Woolworths Price",
		"Woolworths Size",
		"Pak'n Save Price",
		"Pak'n Save Size",
		"Cheaper Store",
		"Price Difference",
		"Percentage Saving",
		"Best Value",
	}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write CSV header: %w", err)
	}

	// Write comparisons
	for _, c := range comparisons {
		wPrice := "-"
		wSize := "-"
		pPrice := "-"
		pSize := "-"

		if c.WoolworthsPrice != nil {
			wPrice = fmt.Sprintf("$%.2f", c.WoolworthsPrice.CurrentPrice)
			wSize = c.WoolworthsPrice.Size
		}

		if c.PaknsavePrice != nil {
			pPrice = fmt.Sprintf("$%.2f", c.PaknsavePrice.CurrentPrice)
			pSize = c.PaknsavePrice.Size
		}

		record := []string{
			c.ProductName,
			wPrice,
			wSize,
			pPrice,
			pSize,
			c.CheaperStore,
			fmt.Sprintf("$%.2f", c.PriceDifference),
			fmt.Sprintf("%.1f%%", c.PercentageSaving),
			c.BestValue,
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("failed to write CSV record: %w", err)
		}
	}

	return nil
}
