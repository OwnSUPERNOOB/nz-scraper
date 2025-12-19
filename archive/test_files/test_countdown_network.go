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
	"github.com/go-rod/rod/lib/proto"
	"github.com/go-rod/stealth"
)

func main() {
	fmt.Println("🔍 Countdown Network Wait Test")
	fmt.Println("Waiting for product data to load via API calls")
	fmt.Println("===============================================\n")

	// Launch browser
	l := launcher.New().Headless(true)
	defer l.Cleanup()
	url := l.MustLaunch()

	browser := rod.New().ControlURL(url).MustConnect()
	defer browser.MustClose()

	page := stealth.MustPage(browser)

	// Enable network monitoring
	router := page.HijackRequests()
	defer router.Stop()
	
	// Monitor for product API calls
	router.MustAdd("*/api/v1/products*", func(ctx *rod.Hijack) {
		fmt.Println("📡 Intercepted product API call:", ctx.Request.URL().String())
		ctx.ContinueRequest(&proto.FetchContinueRequest{})
	})
	
	router.MustAdd("*/api/v1/search*", func(ctx *rod.Hijack) {
		fmt.Println("🔍 Intercepted search API call:", ctx.Request.URL().String())
		ctx.ContinueRequest(&proto.FetchContinueRequest{})
	})
	
	// Continue all other requests
	router.MustAdd("*", func(ctx *rod.Hijack) {
		ctx.ContinueRequest(&proto.FetchContinueRequest{})
	})
	
	go router.Run()

	searchURL := "https://www.woolworths.co.nz/shop/search?search=milk"
	fmt.Printf("🔍 Navigating to: %s\n", searchURL)

	err := page.Timeout(120 * time.Second).Navigate(searchURL)
	if err != nil {
		log.Fatal("Navigation failed:", err)
	}

	page.MustWaitLoad()
	fmt.Println("✅ Page loaded (framework)")

	// Wait for network to be mostly idle
	fmt.Println("\n⏳ Waiting for network activity to settle...")
	time.Sleep(5 * time.Second)

	// Now wait for actual product data to appear
	maxAttempts := 20
	found := false
	
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		fmt.Printf("\n🔄 Attempt %d/%d - Checking for product data...\n", attempt, maxAttempts)
		
		// Scroll to trigger lazy loading
		page.Eval(`() => { 
			window.scrollTo(0, document.body.scrollHeight / 2); 
		}`)
		time.Sleep(500 * time.Millisecond)
		
		html, _ := page.HTML()
		doc, _ := goquery.NewDocumentFromReader(strings.NewReader(html))
		
		// Check for real prices (not $0.00)
		priceElements := doc.Find("[class*='price'], [class*='Price']")
		realPriceCount := 0
		
		priceElements.Each(func(i int, s *goquery.Selection) {
			text := strings.TrimSpace(s.Text())
			// Look for prices that are NOT $0.00
			if strings.Contains(text, "$") && !strings.Contains(text, "$0.00") && !strings.Contains(text, "$0") {
				if realPriceCount < 3 {
					fmt.Printf("   💰 Found real price: %s\n", text)
				}
				realPriceCount++
			}
		})
		
		// Also check for product titles
		titleElements := doc.Find("[class*='product'], [class*='Product'], article")
		titleCount := titleElements.Length()
		
		fmt.Printf("   📊 Found: %d price elements, %d product containers, %d real prices\n", 
			priceElements.Length(), titleCount, realPriceCount)
		
		if realPriceCount >= 5 {
			fmt.Println("\n🎉 SUCCESS! Found real product data!")
			found = true
			
			// Save HTML
			os.WriteFile("/tmp/countdown_products.html", []byte(html), 0644)
			fmt.Println("💾 Saved HTML to /tmp/countdown_products.html")
			
			// Show sample products
			fmt.Println("\n📦 Sample Products Found:")
			doc.Find("article, [class*='product-card'], [class*='ProductCard']").Each(func(i int, s *goquery.Selection) {
				if i < 5 {
					title := strings.TrimSpace(s.Find("[class*='title'], [class*='name'], h3, h2").First().Text())
					price := strings.TrimSpace(s.Find("[class*='price'], [class*='Price']").First().Text())
					
					if title != "" || price != "" {
						fmt.Printf("\n  Product %d:\n", i+1)
						if title != "" {
							fmt.Printf("    Title: %s\n", title)
						}
						if price != "" {
							fmt.Printf("    Price: %s\n", price)
						}
					}
				}
			})
			
			break
		}
		
		if attempt < maxAttempts {
			fmt.Println("   ⏳ Waiting 2 more seconds...")
			time.Sleep(2 * time.Second)
		}
	}
	
	if !found {
		fmt.Println("\n❌ Failed to find product data after", maxAttempts, "attempts")
		fmt.Println("💡 The page might be using a different structure or API")
		
		// Save what we have for debugging
		html, _ := page.HTML()
		os.WriteFile("/tmp/countdown_no_products.html", []byte(html), 0644)
		fmt.Println("💾 Saved HTML to /tmp/countdown_no_products.html for debugging")
	}
}
