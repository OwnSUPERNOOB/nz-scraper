package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/stealth"
)

func main() {
	fmt.Println("🔍 Countdown Stable Wait Test")
	fmt.Println("Waiting for DOM to stabilize with product data")
	fmt.Println("===============================================\n")

	// Launch browser
	l := launcher.New().Headless(true)
	defer l.Cleanup()
	url := l.MustLaunch()

	browser := rod.New().ControlURL(url).MustConnect()
	defer browser.MustClose()

	page := stealth.MustPage(browser)

	searchURL := "https://www.woolworths.co.nz/shop/search?search=milk"
	fmt.Printf("🔍 Navigating to: %s\n", searchURL)

	err := page.Timeout(120 * time.Second).Navigate(searchURL)
	if err != nil {
		log.Fatal("Navigation failed:", err)
	}

	page.MustWaitLoad()
	fmt.Println("✅ Page loaded (framework)")

	// Wait for network to be idle (no requests for 500ms)
	fmt.Println("\n⏳ Waiting for network idle...")
	page.MustWaitIdle()
	fmt.Println("✅ Network idle")

	// Additional wait for rendering
	fmt.Println("⏳ Waiting additional 10 seconds for Angular to render...")
	time.Sleep(10 * time.Second)

	// Now check what we have
	html, _ := page.HTML()
	doc, _ := goquery.NewDocumentFromReader(strings.NewReader(html))

	fmt.Println("\n📊 Checking for content...")
	
	// Try different selectors
	selectors := []string{
		"[data-testid*='product']",
		"[class*='ProductCard']",
		"[class*='product-card']",
		"[class*='SearchProduct']",
		"article",
		"[role='listitem']",
		"[class*='tile']",
		"[class*='Tile']",
		"li[class*='product']",
	}

	for _, selector := range selectors {
		count := doc.Find(selector).Length()
		if count > 0 {
			fmt.Printf("✅ Found %d elements with selector: %s\n", count, selector)
			
			// Show sample content
			doc.Find(selector).Each(func(i int, s *goquery.Selection) {
				if i < 2 {
					text := strings.TrimSpace(s.Text())
					if len(text) > 100 {
						text = text[:100] + "..."
					}
					fmt.Printf("   Sample %d: %s\n", i+1, text)
				}
			})
		}
	}

	// Look for ANY text that might be product-related
	fmt.Println("\n🔍 Searching for product-like content...")
	bodyText := doc.Find("body").Text()
	if strings.Contains(strings.ToLower(bodyText), "milk") {
		fmt.Println("✅ Found 'milk' in page text")
		
		// Find where it appears
		doc.Find("*").Each(func(i int, s *goquery.Selection) {
			text := s.Text()
			if strings.Contains(strings.ToLower(text), "milk") && len(text) < 200 && len(text) > 5 {
				className, _ := s.Attr("class")
				if className != "" {
					fmt.Printf("   In element with class: %s\n", className)
					return
				}
			}
		})
	}

	// Save for inspection
	os.WriteFile("/tmp/countdown_stable.html", []byte(html), 0644)
	fmt.Println("\n💾 Saved HTML to /tmp/countdown_stable.html")
	fmt.Printf("📏 File size: %d KB\n", len(html)/1024)
}
