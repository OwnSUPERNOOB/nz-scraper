package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/go-rod/rod"
	"github.com/go-rod/stealth"
)

// Test configuration
type TestConfig struct {
	ItemName string
	Location string // e.g., "Auckland", "Wellington", "Christchurch"
	MaxResults int
}

// Product represents a scraped product
type Product struct {
	Name        string
	Price       float64
	UnitPrice   string
	Description string
	ImageURL    string
}

// Store represents a PakNSave store location
type Store struct {
	Name     string
	Address  string
	Distance float64 // km from user location (simulated for now)
}

func main() {
	// Get parameters from command line or use defaults
	itemName := "peanut butter"
	location := "Auckland"
	
	if len(os.Args) > 1 {
		itemName = os.Args[1]
	}
	if len(os.Args) > 2 {
		location = os.Args[2]
	}

	config := TestConfig{
		ItemName:   itemName,
		Location:   location,
		MaxResults: 10, // Show first 10 products
	}

	fmt.Println("╔══════════════════════════════════════════════════════════════════╗")
	fmt.Println("║          PAKNSAVE SCRAPER TEST - Full Product Extraction        ║")
	fmt.Println("╚══════════════════════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Printf("🔍 Search Query: \"%s\"\n", config.ItemName)
	fmt.Printf("📍 Location: %s\n", config.Location)
	fmt.Printf("📦 Max Results: %d\n", config.MaxResults)
	fmt.Println()
	fmt.Println(strings.Repeat("─", 70))
	fmt.Println()

	// Step 1: Find closest stores for the location
	fmt.Println("🏪 STEP 1: Finding closest PakNSave stores...")
	stores := findClosestStores(config.Location, 4)
	for i, store := range stores {
		fmt.Printf("   %d. %s\n", i+1, store.Name)
		fmt.Printf("      Address: %s\n", store.Address)
		if store.Distance > 0 {
			fmt.Printf("      Distance: %.1f km\n", store.Distance)
		}
		fmt.Println()
	}

	// Step 2: Scrape products from the first store
	fmt.Println("🌐 STEP 2: Scraping products from closest store...")
	selectedStore := stores[0]
	fmt.Printf("   Using: %s\n\n", selectedStore.Name)

	products, err := scrapeProducts(config.ItemName, selectedStore)
	if err != nil {
		fmt.Printf("❌ ERROR: %v\n", err)
		os.Exit(1)
	}

	// Step 3: Display results
	fmt.Println("✅ STEP 3: Results")
	fmt.Println(strings.Repeat("═", 70))
	fmt.Printf("\n🎯 Found %d products for \"%s\" at %s:\n\n", len(products), config.ItemName, selectedStore.Name)

	displayCount := len(products)
	if displayCount > config.MaxResults {
		displayCount = config.MaxResults
	}

	for i := 0; i < displayCount; i++ {
		p := products[i]
		fmt.Printf("📦 Product #%d\n", i+1)
		fmt.Println(strings.Repeat("─", 70))
		fmt.Printf("   Name:        %s\n", p.Name)
		fmt.Printf("   Price:       $%.2f\n", p.Price)
		if p.UnitPrice != "" {
			fmt.Printf("   Unit Price:  %s\n", p.UnitPrice)
		}
		if p.Description != "" {
			fmt.Printf("   Description: %s\n", p.Description)
		}
		fmt.Println()
	}

	if len(products) > config.MaxResults {
		fmt.Printf("... and %d more products\n\n", len(products)-config.MaxResults)
	}

	// Summary
	fmt.Println(strings.Repeat("═", 70))
	fmt.Println("📊 SUMMARY")
	fmt.Println(strings.Repeat("─", 70))
	fmt.Printf("✅ Total Products Found: %d\n", len(products))
	fmt.Printf("✅ Products Displayed:   %d\n", displayCount)
	fmt.Printf("✅ Store Used:          %s\n", selectedStore.Name)
	fmt.Printf("✅ Search Term:         \"%s\"\n", config.ItemName)
	fmt.Printf("✅ Location:            %s\n", config.Location)
	
	if len(products) > 0 {
		totalPrice := 0.0
		for _, p := range products {
			totalPrice += p.Price
		}
		avgPrice := totalPrice / float64(len(products))
		fmt.Printf("✅ Average Price:       $%.2f\n", avgPrice)
	}
	
	fmt.Println(strings.Repeat("═", 70))
	fmt.Println("\n🎉 TEST COMPLETED SUCCESSFULLY!")
}

// findClosestStores simulates finding closest stores
// In production, this would use geolocation API
func findClosestStores(location string, limit int) []Store {
	// Hardcoded store data for testing
	// In production, this would come from store locator API or scraping
	allStores := map[string][]Store{
		"Auckland": {
			{Name: "PAK'nSAVE Sylvia Park", Address: "286 Mt Wellington Hwy, Mt Wellington, Auckland", Distance: 1.2},
			{Name: "PAK'nSAVE Lincoln Road", Address: "20 Alderman Drive, Henderson, Auckland", Distance: 8.5},
			{Name: "PAK'nSAVE Manukau", Address: "Cnr Great South & Lambie Drive, Manukau, Auckland", Distance: 12.3},
			{Name: "PAK'nSAVE Royal Oak", Address: "582 Manukau Road, Royal Oak, Auckland", Distance: 15.7},
		},
		"Wellington": {
			{Name: "PAK'nSAVE Petone", Address: "Corner Jackson Street & Hutt Road, Petone, Lower Hutt", Distance: 2.1},
			{Name: "PAK'nSAVE Kilbirnie", Address: "70 Rongotai Road, Kilbirnie, Wellington", Distance: 5.4},
			{Name: "PAK'nSAVE Porirua", Address: "55 Titahi Bay Road, Porirua", Distance: 18.2},
			{Name: "PAK'nSAVE Lower Hutt", Address: "Corner High & Queens Drive, Lower Hutt", Distance: 8.9},
		},
		"Christchurch": {
			{Name: "PAK'nSAVE Moorhouse", Address: "185 Moorhouse Avenue, Christchurch Central", Distance: 1.5},
			{Name: "PAK'nSAVE Northlands", Address: "55 Main North Road, Papanui, Christchurch", Distance: 7.8},
			{Name: "PAK'nSAVE Riccarton", Address: "165 Clarence Street, Riccarton, Christchurch", Distance: 3.2},
			{Name: "PAK'nSAVE Hornby", Address: "227 Main South Road, Hornby, Christchurch", Distance: 9.1},
		},
	}

	stores, exists := allStores[location]
	if !exists {
		// Default to Auckland if location not found
		stores = allStores["Auckland"]
	}

	if len(stores) > limit {
		stores = stores[:limit]
	}

	return stores
}

// scrapeProducts scrapes products from PakNSave using Rod + Stealth
func scrapeProducts(itemName string, store Store) ([]Product, error) {
	fmt.Println("   ⏳ Launching browser with stealth mode...")
	
	// Launch browser
	browser := rod.New().MustConnect()
	defer browser.MustClose()

	// Create page with stealth
	page := stealth.MustPage(browser)
	
	// Build search URL
	searchQuery := strings.ReplaceAll(itemName, " ", "%20")
	searchURL := fmt.Sprintf("https://www.paknsave.co.nz/shop/search?q=%s", searchQuery)
	
	fmt.Printf("   🌐 Navigating to: %s\n", searchURL)
	
	// Navigate with timeout
	err := page.Timeout(60 * time.Second).Navigate(searchURL)
	if err != nil {
		return nil, fmt.Errorf("navigation failed: %v", err)
	}

	// Wait for page to fully load
	fmt.Println("   ⏳ Waiting for page to fully load...")
	page.MustWaitLoad()
	time.Sleep(3 * time.Second) // Extra buffer
	
	// Scroll to trigger lazy loading
	fmt.Println("   📜 Scrolling to load more products...")
	for i := 0; i < 3; i++ {
		page.Eval(`() => window.scrollBy(0, window.innerHeight)`)
		time.Sleep(1 * time.Second)
	}
	
	// Final wait for everything to settle
	fmt.Println("   ⏳ Letting prices render...")
	time.Sleep(5 * time.Second)

	// Get HTML
	fmt.Println("   📄 Extracting HTML...")
	html, err := page.HTML()
	if err != nil {
		return nil, fmt.Errorf("failed to get HTML: %v", err)
	}

	// Parse HTML with goquery
	fmt.Println("   🔍 Parsing product data...")
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %v", err)
	}

	// Extract products using real selectors from pakn-scraper
	var products []Product
	
	// Find all product cards
	doc.Find("[data-testid^='product-']").Each(func(i int, productCard *goquery.Selection) {
		product := Product{}

		// Extract name
		titleElem := productCard.Find("[data-testid='product-title']").First()
		product.Name = strings.TrimSpace(titleElem.Text())
		
		if product.Name == "" {
			return // Skip if no name
		}

		// Extract price (dollars + cents combined)
		dollars := strings.TrimSpace(productCard.Find("[data-testid='price-dollars']").First().Text())
		cents := strings.TrimSpace(productCard.Find("[data-testid='price-cents']").First().Text())
		
		if dollars != "" && cents != "" {
			// Combine dollars and cents: "2" + "09" = "2.09"
			priceStr := dollars + "." + cents
			
			// Parse to float
			if price, err := strconv.ParseFloat(priceStr, 64); err == nil {
				product.Price = price
			}
		} else if dollars != "" {
			// If only dollars (no cents)
			if price, err := strconv.ParseFloat(dollars, 64); err == nil {
				product.Price = price
			}
		}

		// Extract unit price (e.g., "$0.56/100g")
		unitPriceElem := productCard.Find("[data-testid='non-promo-unit-price']").First()
		if unitPriceElem.Length() > 0 {
			product.UnitPrice = strings.TrimSpace(unitPriceElem.Text())
		}

		// Extract description/size (in subtitle - e.g., "375g")
		subtitleElem := productCard.Find("[data-testid='product-subtitle']").First()
		if subtitleElem.Length() > 0 {
			product.Description = strings.TrimSpace(subtitleElem.Text())
		}

		// Extract image URL
		img := productCard.Find("img").First()
		if imgSrc, exists := img.Attr("src"); exists {
			product.ImageURL = imgSrc
		}

		// Only add if we got at least a name
		if product.Name != "" {
			products = append(products, product)
		}
	})

	fmt.Printf("   ✅ Extracted %d products\n\n", len(products))

	// If no products found with data-testid, try alternative selectors
	if len(products) == 0 {
		fmt.Println("   ⚠️  No products found with data-testid, trying alternative selectors...")
		
		// Try regex extraction from JSON in page
		reProducts := regexp.MustCompile(`"name":"([^"]+)".*?"price":([\d.]+)`)
		matches := reProducts.FindAllStringSubmatch(html, -1)
		
		for _, match := range matches {
			if len(match) >= 3 {
				var price float64
				fmt.Sscanf(match[2], "%f", &price)
				
				product := Product{
					Name:  match[1],
					Price: price,
				}
				products = append(products, product)
			}
		}
		
		if len(products) > 0 {
			fmt.Printf("   ✅ Found %d products using alternative method\n\n", len(products))
		}
	}

	if len(products) == 0 {
		return nil, fmt.Errorf("no products found - page might have been blocked or selectors changed")
	}

	return products, nil
}
