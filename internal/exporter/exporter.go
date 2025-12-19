package exporter

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"nz-store-scrape/internal/models"
)

// ExportToJSON exports products to a JSON file
func ExportToJSON(products []models.Product, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create JSON file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(products); err != nil {
		return fmt.Errorf("failed to encode JSON: %w", err)
	}

	return nil
}

// ExportToCSV exports products to a CSV file
func ExportToCSV(products []models.Product, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create CSV file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{
		"ID", "Name", "Size", "Price", "Unit Price", "Unit Name",
		"Categories", "Source Site", "Last Updated", "Is On Special",
	}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write CSV header: %w", err)
	}

	// Write products
	for _, p := range products {
		record := []string{
			p.ID,
			p.Name,
			p.Size,
			fmt.Sprintf("%.2f", p.CurrentPrice),
			fmt.Sprintf("%.2f", p.UnitPrice),
			p.UnitName,
			strings.Join(p.Category, ";"),
			p.SourceSite,
			p.LastUpdated.Format(time.RFC3339),
			fmt.Sprintf("%t", p.IsOnSpecial),
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("failed to write CSV record: %w", err)
		}
	}

	return nil
}
