package utils

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"nz-store-scrape/internal/models"
)

// Color codes for terminal output
const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[38;5;117m"
	ColorCyan   = "\033[36m"
	ColorGrey   = "\033[90m"
	ColorWhite  = "\033[37m"
)

// Log prints a colored message
func Log(color string, text string) {
	fmt.Printf("%s%s%s\n", color, text, ColorReset)
}

// LogError prints an error message in red
func LogError(text string) {
	Log(ColorRed, text)
}

// LogProduct prints a product in table format
func LogProduct(product models.Product) {
	unitPriceStr := ""
	if product.UnitPrice > 0 {
		unitPriceStr = fmt.Sprintf("$%.2f /%s", product.UnitPrice, product.UnitName)
	}

	Log(ColorCyan, fmt.Sprintf("%-7s | %-60s | %-17s | $%6.2f | %s",
		product.ID,
		truncate(product.Name, 60),
		truncate(product.Size, 17),
		product.CurrentPrice,
		unitPriceStr,
	))
}

// LogTableHeader prints the table header
func LogTableHeader() {
	Log(ColorYellow, fmt.Sprintf("%-7s | %-60s | %-17s | %-7s | Unit Price", "ID", "Name", "Size", "Price"))
	Log(ColorYellow, strings.Repeat("-", 120))
}

// truncate truncates a string to maxLen
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}

// ToTitleCase converts a string to title case
func ToTitleCase(s string) string {
	words := strings.Fields(s)
	for i, word := range words {
		if len(word) > 0 {
			words[i] = strings.ToUpper(word[:1]) + word[1:]
		}
	}
	return strings.Join(words, " ")
}

// GetTimeElapsed returns elapsed time in human-readable format
func GetTimeElapsed(startTime time.Time) string {
	elapsed := time.Since(startTime)
	seconds := int(elapsed.Seconds())

	if seconds >= 60 {
		minutes := seconds / 60
		secs := seconds % 60
		return fmt.Sprintf("%d:%02d", minutes, secs)
	}
	return fmt.Sprintf("%ds", seconds)
}

// ReadURLsFromFile reads and parses categorised URLs from a file
func ReadURLsFromFile(filename string) ([]models.CategorisedURL, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	var urls []models.CategorisedURL
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parsedURLs := ParseAndCategoriseURL(line)
		if len(parsedURLs) > 0 {
			urls = append(urls, parsedURLs...)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	return urls, nil
}

// ParseAndCategoriseURL parses a URL line with optional categories and pages
// Example: woolworths.co.nz/shop/browse/frozen/ice-cream categories=ice-cream pages=2
func ParseAndCategoriseURL(line string) []models.CategorisedURL {
	// If line doesn't contain desired URL section, return empty
	if !strings.Contains(line, "woolworths.co.nz") {
		return nil
	}

	baseCatURL := models.CategorisedURL{
		Categories: []string{},
	}
	numPages := 1

	// Split line by whitespace
	parts := strings.Fields(line)

	for _, part := range parts {
		// Parse URL
		if strings.Contains(part, "woolworths.co.nz") {
			url := part

			// Add https:// if missing
			if !strings.HasPrefix(url, "http") {
				url = "https://" + url
			}

			// Strip existing query parameters
			if strings.Contains(url, "?") {
				url = url[:strings.Index(url, "?")]
			}

			// Add optimized query parameters
			url += "?page=1&inStockProductsOnly=true"
			baseCatURL.URL = url

			// Parse category from URL if not specified
			if len(baseCatURL.Categories) == 0 {
				urlParts := strings.Split(strings.TrimSuffix(url, "/"), "/")
				if len(urlParts) > 0 {
					baseCatURL.Categories = []string{urlParts[len(urlParts)-1]}
				}
			}
		} else if strings.HasPrefix(part, "categories=") {
			// Parse categories
			catStr := strings.TrimPrefix(part, "categories=")
			baseCatURL.Categories = strings.Split(catStr, ",")
		} else if strings.HasPrefix(part, "pages=") {
			// Parse number of pages
			pagesStr := strings.TrimPrefix(part, "pages=")
			if p, err := strconv.Atoi(pagesStr); err == nil {
				numPages = p
			}
		}
	}

	// Generate URLs for each page
	var result []models.CategorisedURL
	for i := 1; i <= numPages; i++ {
		pageURL := strings.ReplaceAll(baseCatURL.URL, "page=1", fmt.Sprintf("page=%d", i))
		result = append(result, models.CategorisedURL{
			URL:        pageURL,
			Categories: baseCatURL.Categories,
		})
	}

	return result
}

// ValidCategories lists all valid product categories
var ValidCategories = []string{
	// Fresh
	"eggs", "fruit", "fresh-vegetables", "salads-coleslaw",
	"bread", "bread-rolls", "specialty-bread", "bakery-cakes", "bakery-desserts",
	// Chilled
	"milk", "long-life-milk", "sour-cream", "cream", "yoghurt",
	"butter", "cheese", "cheese-slices", "salami", "other-deli-foods",
	// Meat
	"beef-lamb", "chicken", "ham", "bacon", "pork",
	"patties-meatballs", "sausages", "deli-meats", "meat-alternatives",
	"seafood", "salmon",
	// Frozen
	"ice-cream", "ice-blocks", "pies-sausage-rolls", "pizza",
	"pastries-cheesecake", "other-savouries", "frozen-vegetables", "frozen-chips", "frozen-fruit",
	// Pantry
	"chips", "muesli-bars", "chocolate", "sweets-lollies", "biscuits",
	"crackers", "nuts-bulk-mix", "baking", "pasta", "beans-spaghetti",
	"canned-fish", "canned-meat", "soup", "cereal", "spreads", "sauces",
	// Drinks
	"coffee", "black-tea", "green-tea", "herbal-tea", "drinking-chocolate",
	"juice", "soft-drinks", "energy-drinks",
	// Pet
	"cat-food", "cat-treats", "dog-food", "dog-treats",
}
