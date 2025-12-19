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
	fmt.Println("🔍 Countdown Extended Wait Test")
	fmt.Println("===============================\n")

	// Launch browser
	l := launcher.New().Headless(true)
	defer l.Cleanup()
	url := l.MustLaunch()

	browser := rod.New().ControlURL(url).MustConnect()
	defer browser.MustClose()

	page := stealth.MustPage(browser)

	searchURL := "https://www.countdown.co.nz/shop/search?search=milk"
	fmt.Printf("🔍 Navigating to: %s\n", searchURL)

	err := page.Timeout(120 * time.Second).Navigate(searchURL)
	if err != nil {
		log.Fatal("Navigation failed:", err)
	}

	page.MustWaitLoad()
	fmt.Println("✅ Page loaded")

	// Wait progressively and check for products
	for i := 1; i <= 6; i++ {
		fmt.Printf("\n⏳ Waiting %d seconds...\n", i*3)
		time.Sleep(3 * time.Second)
		
		// Scroll
		page.Eval(`() => { 
			window.scrollTo(0, document.body.scrollHeight); 
		}`)
		time.Sleep(1 * time.Second)
		page.Eval(`() => { window.scrollTo(0, 0); }`)
		
		// Check HTML
		html, _ := page.HTML()
		doc, _ := goquery.NewDocumentFromReader(strings.NewReader(html))
		
		// Try various selectors
		selectors := map[string]string{
			"data-testid product": "[data-testid^='product']",
			"product class": "[class*='Product']",
			"article": "article",
			"any div with price": "div:contains('$')",
		}
		
		found := false
		for name, selector := range selectors {
			count := doc.Find(selector).Length()
			if count > 0 {
				fmt.Printf("   ✓ Found %d elements with %s\n", count, name)
				found = true
			}
		}
		
		if found {
			fmt.Println("\n🎉 Products appeared!")
			
			// Save HTML
			os.WriteFile("/tmp/countdown_loaded.html", []byte(html), 0644)
			fmt.Println("💾 Saved HTML to /tmp/countdown_loaded.html")
			
			//  Show sample
			fmt.Println("\n📦 Sample product elements:")
			doc.Find("article").Each(func(i int, s *goquery.Selection) {
				if i < 2 {
					fmt.Printf("\nArticle %d:\n", i+1)
					fmt.Printf("  Classes: %s\n", s.AttrOr("class", "none"))
					fmt.Printf("  Text preview: %s\n", strings.TrimSpace(s.Text()[:min(100, len(s.Text()))]))
				}
			})
			break
		} else {
			fmt.Println("   ❌ No products found yet...")
		}
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
