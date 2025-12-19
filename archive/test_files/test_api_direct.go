package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// API Response structures based on Woolworths API
type ProductSearchResponse struct {
	Products struct {
		Items []Product `json:"items"`
		Total int       `json:"total"`
	} `json:"products"`
}

type Product struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Brand           string  `json:"brand"`
	Price           Price   `json:"price"`
	Images          []Image `json:"images"`
	IsOnSpecial     bool    `json:"isOnSpecial"`
	AvailableOnline bool    `json:"availableOnline"`
	Size            string  `json:"size"`
	Barcode         string  `json:"barcode"`
}

type Price struct {
	Original      float64 `json:"originalPrice"`
	Sale          float64 `json:"salePrice"`
	SaveAmount    float64 `json:"saveAmount"`
	IsOnSpecial   bool    `json:"isOnSpecial"`
	PromotionType string  `json:"promotionType"`
}

type Image struct {
	URL  string `json:"big"`
	Type string `json:"type"`
}

func main() {
	fmt.Println("🛒 Woolworths NZ API Scraper")
	fmt.Println("Using direct API calls - no browser needed!")
	fmt.Println("==========================================\n")

	// Test with milk search
	products, err := searchProducts("milk", 48)
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		return
	}

	fmt.Printf("✅ Found %d products\n\n", len(products))

	// Display first 10 products
	for i, product := range products {
		if i >= 10 {
			break
		}

		fmt.Printf("📦 Product %d:\n", i+1)
		fmt.Printf("   Name: %s\n", product.Name)
		fmt.Printf("   Brand: %s\n", product.Brand)
		fmt.Printf("   Price: $%.2f", product.Price.Sale)
		if product.Price.IsOnSpecial {
			fmt.Printf(" (was $%.2f) 🏷️ SPECIAL!\n", product.Price.Original)
		} else {
			fmt.Println()
		}
		fmt.Printf("   Size: %s\n", product.Size)
		fmt.Printf("   Available: %v\n", product.AvailableOnline)
		if len(product.Images) > 0 {
			fmt.Printf("   Image: %s\n", product.Images[0].URL)
		}
		fmt.Println()
	}

	// Now test specials
	fmt.Println("\n🏷️  Fetching SPECIALS...\n")
	specials, err := getSpecials(100)
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		return
	}

	fmt.Printf("✅ Found %d products on special\n\n", len(specials))

	// Display first 10 specials
	specialCount := 0
	for _, product := range specials {
		if specialCount >= 10 {
			break
		}
		if product.Price.IsOnSpecial {
			specialCount++
			fmt.Printf("🏷️  Special %d:\n", specialCount)
			fmt.Printf("   Name: %s\n", product.Name)
			fmt.Printf("   Price: $%.2f (save $%.2f)\n", product.Price.Sale, product.Price.SaveAmount)
			fmt.Println()
		}
	}
}

func searchProducts(query string, size int) ([]Product, error) {
	url := fmt.Sprintf("https://www.woolworths.co.nz/api/v2/dynamic-content?url=/shop/searchproducts&searchString=%s&targetContext=Search",
		query)

	fmt.Printf("🔍 Calling API: %s\n\n", url)

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	// Add headers to look like a real browser
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux aarch64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "en-NZ,en-US;q=0.9,en;q=0.8")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	req.Header.Set("Referer", "https://www.woolworths.co.nz/shop/search")
	req.Header.Set("Origin", "https://www.woolworths.co.nz")
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Connection", "keep-alive")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var response ProductSearchResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	return response.Products.Items, nil
}

func getSpecials(size int) ([]Product, error) {
	// The specials endpoint - you can adjust the URL based on what you found
	url := fmt.Sprintf("https://www.woolworths.co.nz/api/v1/products?target=search&search=&isSpecial=true&inStockProductsOnly=false&size=%d", size)

	fmt.Printf("🔍 Calling Specials API: %s\n\n", url)

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux aarch64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "en-NZ,en-US;q=0.9,en;q=0.8")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	req.Header.Set("Referer", "https://www.woolworths.co.nz/shop/browse/specials")
	req.Header.Set("Origin", "https://www.woolworths.co.nz")
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Connection", "keep-alive")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var response ProductSearchResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	return response.Products.Items, nil
}
