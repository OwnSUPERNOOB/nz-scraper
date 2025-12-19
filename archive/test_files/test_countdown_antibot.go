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
	fmt.Println("🔍 Countdown Anti-Bot Bypass Test")
	fmt.Println("Using enhanced stealth + real browser simulation")
	fmt.Println("===============================================\n")

	// Launch browser with flags to appear more like a real browser
	path, _ := launcher.LookPath()
	u := launcher.New().
		Bin(path).
		Headless(true).
		Set("disable-blink-features", "AutomationControlled").
		Set("disable-features", "IsolateOrigins,site-per-process").
		Set("user-agent", "Mozilla/5.0 (X11; Linux aarch64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36").
		MustLaunch()

	browser := rod.New().ControlURL(u).MustConnect()
	defer browser.MustClose()

	page := stealth.MustPage(browser)

	// Set additional properties to hide automation
	page.MustEval(`() => {
		// Override navigator.webdriver
		Object.defineProperty(navigator, 'webdriver', {
			get: () => false,
		});
		
		// Add missing chrome object
		window.chrome = {
			runtime: {},
		};
		
		// Override permissions
		const originalQuery = window.navigator.permissions.query;
		window.navigator.permissions.query = (parameters) => (
			parameters.name === 'notifications' ?
				Promise.resolve({ state: Notification.permission }) :
				originalQuery(parameters)
		);
	}`)

	searchURL := "https://www.woolworths.co.nz/shop/browse/specials"
	fmt.Printf("🔍 Navigating to: %s\n", searchURL)

	err := page.Timeout(120 * time.Second).Navigate(searchURL)
	if err != nil {
		log.Fatal("Navigation failed:", err)
	}

	page.MustWaitLoad()
	fmt.Println("✅ Page loaded (framework)")

	// Wait longer for the Angular app to potentially initialize
	fmt.Println("\n⏳ Waiting 20 seconds for app initialization...")
	time.Sleep(20 * time.Second)

	// Check the page
	html, _ := page.HTML()
	doc, _ := goquery.NewDocumentFromReader(strings.NewReader(html))

	// Check for error
	if strings.Contains(html, "App not loaded") {
		fmt.Println("❌ Still getting 'App not loaded' error")
		fmt.Println("💡 The site is detecting automation despite stealth mode")
	} else {
		fmt.Println("✅ No 'App not loaded' error found!")
	}

	// Check for products
	fmt.Println("\n📊 Checking for product elements...")
	
	selectors := []string{
		"[class*='product']",
		"[class*='Product']",
		"article",
		"[data-testid*='product']",
	}

	foundAny := false
	for _, selector := range selectors {
		count := doc.Find(selector).Length()
		if count > 0 {
			fmt.Printf("✅ Found %d elements with selector: %s\n", count, selector)
			foundAny = true
			
			// Show sample
			doc.Find(selector).Each(func(i int, s *goquery.Selection) {
				if i < 2 {
					text := strings.TrimSpace(s.Text())
					if len(text) > 100 {
						text = text[:100] + "..."
					}
					if text != "" {
						fmt.Printf("   Sample %d: %s\n", i+1, text)
					}
				}
			})
		}
	}

	if !foundAny {
		fmt.Println("❌ No product elements found")
	}

	// Save HTML
	os.WriteFile("/tmp/countdown_antibot.html", []byte(html), 0644)
	fmt.Printf("\n💾 Saved HTML (%d KB) to /tmp/countdown_antibot.html\n", len(html)/1024)

	// Try a simple direct API call as alternative
	fmt.Println("\n💡 Alternative Approach:")
	fmt.Println("The site may require a direct API approach instead of browser automation.")
	fmt.Println("Consider using the network tools to find the product API endpoint,")
	fmt.Println("then making direct HTTP requests with proper headers.")
}
