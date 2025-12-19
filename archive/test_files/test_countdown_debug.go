package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/go-rod/rod"
	"github.com/go-rod/stealth"
)

func main() {
	browser := rod.New().MustConnect()
	defer browser.MustClose()

	page := stealth.MustPage(browser)

	searchURL := "https://www.countdown.co.nz/shop/search?search=milk"
	fmt.Printf("🔍 Navigating to: %s\n", searchURL)

	err := page.Timeout(60 * time.Second).Navigate(searchURL)
	if err != nil {
		fmt.Printf("❌ Navigation failed: %v\n", err)
		os.Exit(1)
	}

	page.MustWaitLoad()
	fmt.Println("⏳ Waiting for page to render...")
	time.Sleep(3 * time.Second)

	// Scroll to trigger lazy loading
	for i := 0; i < 3; i++ {
		page.Eval(`() => window.scrollBy(0, window.innerHeight)`)
		time.Sleep(1 * time.Second)
	}

	time.Sleep(5 * time.Second)

	html, err := page.HTML()
	if err != nil {
		fmt.Printf("❌ Failed to get HTML: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("📄 HTML size: %d bytes\n\n", len(html))

	// Save HTML for inspection
	os.WriteFile("/tmp/countdown_page.html", []byte(html), 0644)
	fmt.Println("💾 Saved HTML to /tmp/countdown_page.html")

	// Parse HTML
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		fmt.Printf("❌ Failed to parse HTML: %v\n", err)
		os.Exit(1)
	}

	// Try to find common selectors
	fmt.Println("\n🔍 SEARCHING FOR PRODUCT ELEMENTS:")
	fmt.Println("=====================================")

	testSelectors := []string{
		"[data-testid='product-card']",
		"[data-testid^='product']",
		"[data-type='product-tile']",
		".product-item",
		".product-card",
		"article[class*='product']",
		"[class*='ProductCard']",
		"[class*='product-card']",
		"[class*='ProductTile']",
		"div[class*='Product']",
	}

	for _, selector := range testSelectors {
		found := doc.Find(selector)
		count := found.Length()
		if count > 0 {
			fmt.Printf("✅ Found %d elements with selector: %s\n", count, selector)
			
			// Get the class names of first element
			if count > 0 {
				firstElem := found.First()
				if class, exists := firstElem.Attr("class"); exists {
					fmt.Printf("   First element classes: %s\n", class)
				}
				if dataTestId, exists := firstElem.Attr("data-testid"); exists {
					fmt.Printf("   First element data-testid: %s\n", dataTestId)
				}
			}
		}
	}

	// Check for price elements
	fmt.Println("\n🔍 SEARCHING FOR PRICE ELEMENTS:")
	fmt.Println("=====================================")

	priceSelectors := []string{
		"[data-testid='price-dollars']",
		"[data-testid='price-cents']",
		"[data-testid*='price']",
		".price-dollars",
		".price-cents",
		"[class*='price']",
		"[class*='Price']",
	}

	for _, selector := range priceSelectors {
		found := doc.Find(selector)
		count := found.Length()
		if count > 0 {
			fmt.Printf("✅ Found %d elements with selector: %s\n", count, selector)
			if count > 0 {
				firstText := strings.TrimSpace(found.First().Text())
				if firstText != "" {
					fmt.Printf("   First element text: %s\n", firstText)
				}
				if class, exists := found.First().Attr("class"); exists {
					fmt.Printf("   First element classes: %s\n", class)
				}
			}
		}
	}

	// Look at page structure
	fmt.Println("\n🔍 PAGE STRUCTURE:")
	fmt.Println("=====================================")
	
	// Check if it's the main page or Cloudflare
	title := doc.Find("title").First().Text()
	fmt.Printf("Page title: %s\n", title)

	// Check for Cloudflare
	if strings.Contains(strings.ToLower(html), "cloudflare") && len(html) < 50000 {
		fmt.Println("⚠️  WARNING: Might be Cloudflare challenge page!")
	}

	// Print first few product-looking divs
	fmt.Println("\n📦 Sample HTML snippets (first 3 product-like elements):")
	fmt.Println("=====================================")
	
	possibleProducts := doc.Find("article, [class*='product'], [class*='Product']").First()
	if possibleProducts.Length() > 0 {
		htmlSnippet, _ := possibleProducts.Html()
		if len(htmlSnippet) > 500 {
			htmlSnippet = htmlSnippet[:500] + "..."
		}
		fmt.Println(htmlSnippet)
	}
}
