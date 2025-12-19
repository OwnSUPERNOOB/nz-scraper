package comparison

import (
	"fmt"
	"strings"

	"nz-store-scrape/internal/models"
)

// PriceComparison represents a product price comparison between stores
type PriceComparison struct {
	ProductName      string              `json:"productName"`
	WoolworthsPrice  *models.Product     `json:"woolworths,omitempty"`
	PaknsavePrice    *models.Product     `json:"paknsave,omitempty"`
	CheaperStore     string              `json:"cheaperStore"`
	PriceDifference  float64             `json:"priceDifference"`
	PercentageSaving float64             `json:"percentageSaving"`
	BestValue        string              `json:"bestValue"`
}

// ComparisonStats holds overall statistics
type ComparisonStats struct {
	TotalProducts          int     `json:"totalProducts"`
	WoolworthsCheaper      int     `json:"woolworthsCheaper"`
	PaknsaveCheaper        int     `json:"paknsaveCheaper"`
	SamePrice              int     `json:"samePrice"`
	WoolworthsOnly         int     `json:"woolworthsOnly"`
	PaknsaveOnly           int     `json:"paknsaveOnly"`
	TotalSavingsWoolworths float64 `json:"totalSavingsWoolworths"`
	TotalSavingsPaknsave   float64 `json:"totalSavingsPaknsave"`
}

// CompareProducts compares products from two stores and returns comparisons
func CompareProducts(woolworths, paknsave []models.Product) ([]PriceComparison, ComparisonStats) {
	var comparisons []PriceComparison
	stats := ComparisonStats{}

	// Create maps for faster lookup
	woolworthsMap := make(map[string]*models.Product)
	paknsaveMap := make(map[string]*models.Product)

	for i := range woolworths {
		key := normalizeProductName(woolworths[i].Name)
		woolworthsMap[key] = &woolworths[i]
	}

	for i := range paknsave {
		key := normalizeProductName(paknsave[i].Name)
		paknsaveMap[key] = &paknsave[i]
	}

	// Track processed products
	processed := make(map[string]bool)

	// Compare matching products
	for key, wProduct := range woolworthsMap {
		pProduct, exists := paknsaveMap[key]
		
		comparison := PriceComparison{
			ProductName:     wProduct.Name,
			WoolworthsPrice: wProduct,
		}

		if exists {
			comparison.PaknsavePrice = pProduct
			comparison.PriceDifference = wProduct.CurrentPrice - pProduct.CurrentPrice

			if wProduct.CurrentPrice < pProduct.CurrentPrice {
				comparison.CheaperStore = "Woolworths"
				comparison.PercentageSaving = (comparison.PriceDifference / pProduct.CurrentPrice) * 100
				stats.WoolworthsCheaper++
				stats.TotalSavingsWoolworths += -comparison.PriceDifference
			} else if pProduct.CurrentPrice < wProduct.CurrentPrice {
				comparison.CheaperStore = "Pak'n Save"
				comparison.PercentageSaving = (-comparison.PriceDifference / wProduct.CurrentPrice) * 100
				stats.PaknsaveCheaper++
				stats.TotalSavingsPaknsave += comparison.PriceDifference
			} else {
				comparison.CheaperStore = "Same Price"
				comparison.PercentageSaving = 0
				stats.SamePrice++
			}

			// Compare unit prices for best value
			if wProduct.UnitPrice > 0 && pProduct.UnitPrice > 0 {
				if wProduct.UnitPrice < pProduct.UnitPrice {
					comparison.BestValue = fmt.Sprintf("Woolworths ($%.2f/%s vs $%.2f/%s)",
						wProduct.UnitPrice, wProduct.UnitName, pProduct.UnitPrice, pProduct.UnitName)
				} else if pProduct.UnitPrice < wProduct.UnitPrice {
					comparison.BestValue = fmt.Sprintf("Pak'n Save ($%.2f/%s vs $%.2f/%s)",
						pProduct.UnitPrice, pProduct.UnitName, wProduct.UnitPrice, wProduct.UnitName)
				} else {
					comparison.BestValue = "Same unit price"
				}
			}

			processed[key] = true
		} else {
			comparison.CheaperStore = "Woolworths Only"
			stats.WoolworthsOnly++
		}

		comparisons = append(comparisons, comparison)
	}

	// Add Pak'n Save only products
	for key, pProduct := range paknsaveMap {
		if !processed[key] {
			comparison := PriceComparison{
				ProductName:    pProduct.Name,
				PaknsavePrice:  pProduct,
				CheaperStore:   "Pak'n Save Only",
			}
			comparisons = append(comparisons, comparison)
			stats.PaknsaveOnly++
		}
	}

	stats.TotalProducts = len(comparisons)
	return comparisons, stats
}

// normalizeProductName normalizes product names for comparison
func normalizeProductName(name string) string {
	// Convert to lowercase
	normalized := strings.ToLower(name)
	
	// Remove common variations
	normalized = strings.ReplaceAll(normalized, "woolworths ", "")
	normalized = strings.ReplaceAll(normalized, "value ", "")
	normalized = strings.ReplaceAll(normalized, "homebrand ", "")
	normalized = strings.ReplaceAll(normalized, "pams ", "")
	
	// Remove extra spaces
	normalized = strings.Join(strings.Fields(normalized), " ")
	
	return normalized
}

// FindBestDeals returns the top N best deals (highest savings)
func FindBestDeals(comparisons []PriceComparison, n int) []PriceComparison {
	// Sort by absolute price difference
	sorted := make([]PriceComparison, len(comparisons))
	copy(sorted, comparisons)

	// Simple bubble sort for top N
	for i := 0; i < len(sorted)-1; i++ {
		for j := 0; j < len(sorted)-i-1; j++ {
			if abs(sorted[j].PriceDifference) < abs(sorted[j+1].PriceDifference) {
				sorted[j], sorted[j+1] = sorted[j+1], sorted[j]
			}
		}
	}

	if n > len(sorted) {
		n = len(sorted)
	}

	return sorted[:n]
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
