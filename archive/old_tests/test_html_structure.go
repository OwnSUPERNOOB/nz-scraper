package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/chromedp/chromedp"
)

func main() {
	fmt.Println("🧪 Testing NZ Store Scraping - HTML Structure Analysis")
	fmt.Println("=" + strings.Repeat("=", 70))
	fmt.Println()
	
	// Test all three sites
	sites := []struct {
		name string
		url  string
	}{
		{"PakNSave", "https://www.paknsave.co.nz/shop/search?q=peanut+butter"},
		{"Woolworths", "https://www.woolworths.co.nz/shop/search?q=peanut+butter"},
		{"New World", "https://www.newworld.co.nz/shop/search?q=peanut+butter"},
	}
	
	for _, site := range sites {
		fmt.Printf("\n🔍 Testing %s\n", site.name)
		fmt.Println(strings.Repeat("-", 70))
		
		html, err := fetchWithBrowser(site.url)
		if err != nil {
			log.Printf("❌ Error fetching %s: %v\n", site.name, err)
			continue
		}
		
		analyzeHTML(site.name, html)
		
		// Save HTML to file for manual inspection
		filename := fmt.Sprintf("/tmp/%s_search.html", strings.ToLower(strings.ReplaceAll(site.name, " ", "_")))
		os.WriteFile(filename, []byte(html), 0644)
		fmt.Printf("💾 Saved HTML to: %s\n", filename)
	}
	
	fmt.Println("\n" + strings.Repeat("=", 70))
	fmt.Println("✅ Testing complete! Check the output above for HTML structure.")
}

func fetchWithBrowser(url string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	// Create Chrome instance
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
	)

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(ctx, opts...)
	defer cancelAlloc()

	taskCtx, cancelTask := chromedp.NewContext(allocCtx)
	defer cancelTask()

	var htmlContent string

	// Navigate and get HTML
	err := chromedp.Run(taskCtx,
		chromedp.Navigate(url),
		chromedp.Sleep(30*time.Second), // Wait longer for Cloudflare (increased from 8s to 30s)
		chromedp.OuterHTML("html", &htmlContent),
	)

	if err != nil {
		return "", fmt.Errorf("chromedp error: %v", err)
	}

	return htmlContent, nil
}

func analyzeHTML(siteName, html string) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		log.Printf("Error parsing HTML: %v\n", err)
		return
	}

	// Check page title
	title := doc.Find("title").Text()
	fmt.Printf("📄 Page Title: %s\n", title)
	
	// Check if Cloudflare challenge is present
	if strings.Contains(strings.ToLower(html), "cloudflare") && strings.Contains(strings.ToLower(html), "challenge") {
		fmt.Println("⚠️  Cloudflare challenge detected!")
	}
	
	// Look for common product container patterns
	fmt.Println("\n🔎 Searching for product containers:")
	
	selectors := []string{
		".product",
		".product-card",
		".fs-product-card",
		"[data-testid*='product']",
		".product-tile",
		".product-item",
		"article",
		".card",
		".item",
		"[class*='product']",
		"[class*='Product']",
		"[class*='item']",
		"[class*='Item']",
	}
	
	foundSelectors := []string{}
	for _, sel := range selectors {
		count := doc.Find(sel).Length()
		if count > 0 {
			fmt.Printf("   ✓ %-30s : %d elements\n", sel, count)
			foundSelectors = append(foundSelectors, sel)
		}
	}
	
	if len(foundSelectors) == 0 {
		fmt.Println("   ❌ No product containers found with common selectors")
	}
	
	// Analyze first few divs with classes
	fmt.Println("\n📦 First 15 div classes found:")
	count := 0
	doc.Find("div[class]").Each(func(i int, s *goquery.Selection) {
		if count >= 15 {
			return
		}
		if class, exists := s.Attr("class"); exists && class != "" {
			fmt.Printf("   %d: %s\n", count+1, class)
			count++
		}
	})
	
	// Look for product names
	fmt.Println("\n🏷️  Looking for product names (first 5):")
	nameSelectors := []string{"h2", "h3", "h4", ".name", ".title", "[class*='name']", "[class*='title']"}
	foundNames := 0
	for _, sel := range nameSelectors {
		doc.Find(sel).Each(func(i int, s *goquery.Selection) {
			if foundNames >= 5 {
				return
			}
			text := strings.TrimSpace(s.Text())
			if len(text) > 0 && len(text) < 100 && strings.Contains(strings.ToLower(text), "peanut") {
				fmt.Printf("   ✓ [%s]: %s\n", sel, text)
				foundNames++
			}
		})
	}
	if foundNames == 0 {
		fmt.Println("   ❌ No product names containing 'peanut' found")
	}
	
	// Look for prices
	fmt.Println("\n💰 Looking for prices (first 5):")
	priceSelectors := []string{".price", "[class*='price']", "[class*='Price']", "span"}
	foundPrices := 0
	doc.Find(strings.Join(priceSelectors, ",")).Each(func(i int, s *goquery.Selection) {
		if foundPrices >= 5 {
			return
		}
		text := strings.TrimSpace(s.Text())
		if strings.Contains(text, "$") && len(text) < 20 {
			fmt.Printf("   ✓ %s\n", text)
			foundPrices++
		}
	})
	if foundPrices == 0 {
		fmt.Println("   ❌ No prices found")
	}
	
	// Check for images
	imgCount := doc.Find("img").Length()
	fmt.Printf("\n🖼️  Total images found: %d\n", imgCount)
	
	// Look for specific data attributes
	fmt.Println("\n🔖 Looking for data attributes:")
	dataAttrs := []string{"data-testid", "data-product", "data-id", "data-sku"}
	for _, attr := range dataAttrs {
		count := doc.Find(fmt.Sprintf("[%s]", attr)).Length()
		if count > 0 {
			fmt.Printf("   ✓ %-20s : %d elements\n", attr, count)
		}
	}
	
	fmt.Println()
}
