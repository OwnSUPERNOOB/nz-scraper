package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/stealth"
)

func main() {
	fmt.Println("🧪 Testing Rod + Stealth on PakNSave...")
	fmt.Println("=" + strings.Repeat("=", 70))

	// Launch browser - Rod will auto-download if needed
	browser := rod.New().MustConnect()
	defer browser.MustClose()

	// Create page with stealth plugin applied
	page := stealth.MustPage(browser)

	// Test URL - PakNSave search for "peanut butter"
	testURL := "https://www.paknsave.co.nz/shop/search?q=peanut%20butter"
	
	fmt.Printf("📍 Navigating to: %s\n", testURL)
	fmt.Println("⏳ Waiting for page to load...")
	
	// Navigate and wait
	err := page.Timeout(60 * time.Second).Navigate(testURL)
	if err != nil {
		fmt.Printf("❌ Navigation error: %v\n", err)
		os.Exit(1)
	}

	// Wait a bit for content to load
	time.Sleep(5 * time.Second)

	// Get page HTML
	html, err := page.HTML()
	if err != nil {
		fmt.Printf("❌ Error getting HTML: %v\n", err)
		os.Exit(1)
	}

	// Save HTML to file
	outputFile := "/tmp/paknsave_rod_test.html"
	err = os.WriteFile(outputFile, []byte(html), 0644)
	if err != nil {
		fmt.Printf("❌ Error saving HTML: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("💾 Saved HTML to: %s\n", outputFile)
	fmt.Printf("📄 HTML size: %d bytes\n", len(html))
	fmt.Println()

	// Check if we got blocked by Cloudflare
	isCloudflare := strings.Contains(html, "Just a moment") ||
		strings.Contains(html, "Checking your browser") ||
		strings.Contains(html, "challenge-platform") ||
		strings.Contains(html, "cf-challenge")

	// Check if we got real product data
	hasProducts := strings.Contains(html, "data-testid=\"product-title\"") ||
		strings.Contains(html, "fs-product-card") ||
		strings.Contains(html, "product-title")

	fmt.Println("🔍 ANALYSIS:")
	fmt.Println(strings.Repeat("-", 72))

	if isCloudflare {
		fmt.Println("❌ CLOUDFLARE CHALLENGE DETECTED!")
		fmt.Println("   • Page contains Cloudflare challenge elements")
		fmt.Println("   • Rod + Stealth did NOT bypass protection")
		fmt.Println()
		fmt.Println("💡 This means we need:")
		fmt.Println("   1. Additional stealth configuration")
		fmt.Println("   2. Longer wait times for challenge solving")
		fmt.Println("   3. Or alternative approach (Playwright-Go)")
	} else if hasProducts {
		fmt.Println("✅ SUCCESS! CLOUDFLARE BYPASSED!")
		fmt.Println("   • Page contains product data elements")
		fmt.Println("   • Rod + Stealth successfully accessed the page")
		fmt.Println()
		fmt.Println("🎉 Next steps:")
		fmt.Println("   1. Extract product data using real selectors")
		fmt.Println("   2. Implement scroll simulation")
		fmt.Println("   3. Add proper delays (11s) and retries")
		fmt.Println("   4. Test on all 3 sites")
	} else {
		fmt.Println("⚠️  UNKNOWN RESULT")
		fmt.Printf("   • HTML size: %d bytes\n", len(html))
		fmt.Println("   • No Cloudflare challenge detected")
		fmt.Println("   • No product data detected")
		fmt.Println()
		fmt.Println("📝 Manual inspection needed:")
		fmt.Printf("   Check %s\n", outputFile)
	}

	fmt.Println(strings.Repeat("=", 72))

	// Get page title for additional info
	title := page.MustInfo().Title
	fmt.Printf("📋 Page Title: %s\n", title)

	// Try to find product elements
	fmt.Println()
	fmt.Println("🔎 Looking for product elements...")
	
	// Try different selectors
	selectors := []string{
		"[data-testid='product-title']",
		".fs-product-card",
		"[data-testid='price-dollars']",
		".product-title",
	}

	for _, selector := range selectors {
		elements, _ := page.Elements(selector)
		if elements != nil && len(elements) > 0 {
			fmt.Printf("   ✅ Found %d elements with selector: %s\n", len(elements), selector)
		} else {
			fmt.Printf("   ❌ No elements found with selector: %s\n", selector)
		}
	}

	fmt.Println()
	fmt.Println("✨ Test completed!")
}
