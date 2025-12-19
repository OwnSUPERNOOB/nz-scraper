package handlers

import (
	"fmt"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"nz-store-scrape/models"
	"nz-store-scrape/scrapers"
	"nz-store-scrape/utils"
)

// Handler holds dependencies for HTTP handlers
type Handler struct {
	cache *utils.Cache
}

// NewHandler creates a new Handler
func NewHandler(cache *utils.Cache) *Handler {
	return &Handler{cache: cache}
}

// SearchHandler handles /search requests
func (h *Handler) SearchHandler(c *gin.Context) {
	var req models.SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get coordinates from request
	lat, lon, err := req.GetCoordinates()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Create cache key using coordinates or location
	cacheKey := ""
	if req.Location != "" {
		cacheKey = req.Location + "|" + req.ItemName
	} else {
		cacheKey = utils.FormatFloat(lat) + "," + utils.FormatFloat(lon) + "|" + req.ItemName
	}

	// Check cache
	if v, ok := h.cache.Get(cacheKey); ok {
		c.JSON(http.StatusOK, v)
		return
	}

	// Find nearest 4 stores for each company
	paknsaveStores := scrapers.GetPakNSaveStores(lat, lon)
	countdownStores := scrapers.GetCountdownStores(lat, lon)
	// newworldStores := scrapers.GetNewWorldStores(lat, lon) // TODO: Add New World scraper

	// Map to collect all products by name for comparison
	productMap := make(map[string]*models.ProductComparison)
	var mu sync.Mutex

	// Function to scrape a store and add to product map
	scrapeStore := func(storeLoc scrapers.StoreLocation, company string, scrapeFunc func(string, string, int) ([]models.Product, error)) {
		products, err := scrapeFunc(req.ItemName, storeLoc.Name, 20)
		if err != nil {
			fmt.Printf("Error scraping %s: %v\n", storeLoc.Name, err)
			return
		}

		mu.Lock()
		defer mu.Unlock()

		for _, product := range products {
			// Use product name as key (could be improved with SKU matching)
			key := product.Name
			
			if _, exists := productMap[key]; !exists {
				productMap[key] = &models.ProductComparison{
					ProductName:  product.Name,
					Size:         product.Size,
					StorePrices:  []models.StorePriceInfo{},
					ProductImage: product.ProductImage,
				}
			}

			// Add this store's price
			storePrice := models.StorePriceInfo{
				StoreName:    storeLoc.Name,
				StoreAddress: storeLoc.Address,
				Distance:     fmt.Sprintf("%.1f", storeLoc.Distance),
				Price:        product.Price,
				UnitPrice:    product.UnitPrice,
				ProductURL:   product.ProductURL,
			}
			productMap[key].StorePrices = append(productMap[key].StorePrices, storePrice)

			// Update lowest price
			if productMap[key].LowestPrice == nil || storePrice.Price < productMap[key].LowestPrice.Price {
				productMap[key].LowestPrice = &storePrice
			}
		}
	}

	// Scrape all stores concurrently
	var wg sync.WaitGroup

	// PakNSave stores
	for _, store := range paknsaveStores {
		wg.Add(1)
		go func(s scrapers.StoreLocation) {
			defer wg.Done()
			scrapeStore(s, "PAK'nSAVE", scrapers.ScrapePakNSave)
		}(store)
	}

	// Countdown stores
	for _, store := range countdownStores {
		wg.Add(1)
		go func(s scrapers.StoreLocation) {
			defer wg.Done()
			scrapeStore(s, "Countdown", scrapers.ScrapeCountdown)
		}(store)
	}

	// Wait for all scraping to complete
	wg.Wait()

	// Convert map to slice
	var productComparisons []models.ProductComparison
	for _, pc := range productMap {
		productComparisons = append(productComparisons, *pc)
	}

	locationStr := req.Location
	if locationStr == "" {
		locationStr = fmt.Sprintf("%.4f,%.4f", lat, lon)
	}

	resp := models.SearchResponse{
		Location:           locationStr,
		ItemName:           req.ItemName,
		ProductComparisons: productComparisons,
		Results:            []models.CompanyResults{}, // Empty for now, keeping for compatibility
	}

	// Store in cache
	h.cache.Set(cacheKey, resp)

	c.JSON(http.StatusOK, resp)
}
