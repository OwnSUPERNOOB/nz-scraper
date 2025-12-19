package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"nz-store-scrape/scrapers"
)

func main() {
	fmt.Println("🚀 Advanced Stealth Test - NZ Store Scraping")
	fmt.Println("=======================================================================")
	fmt.Println()

	sites := []struct {
		name     string
		url      string
		selector string // Element to wait for
		filename string
	}{
		{
			name:     "PakNSave",
			url:      "https://www.paknsave.co.nz/shop/search?q=peanut+butter",
			selector: "body",
			filename: "/tmp/paknsave_stealth.html",
		},
		{
			name:     "Woolworths",
			url:      "https://www.woolworths.co.nz/shop/search?q=peanut+butter",
			selector: "body",
			filename: "/tmp/woolworths_stealth.html",
		},
		{
			name:     "New World",
			url:      "https://www.newworld.co.nz/shop/search?q=peanut+butter",
			selector: "body",
			filename: "/tmp/new_world_stealth.html",
		},
	}

	for _, site := range sites {
		fmt.Printf("🔍 Testing %s (Advanced Stealth Mode)\n", site.name)
		fmt.Println("----------------------------------------------------------------------")

		// Use advanced stealth fetching with 60 second max wait
		html, err := scrapers.FetchWithAdvancedStealth(site.url, site.selector, 60)
		if err != nil {
			log.Printf("❌ Error fetching %s: %v\n", site.name, err)
			fmt.Println("OR")
			continue
		}

		// Save HTML
		os.WriteFile(site.filename, []byte(html), 0644)

		// Analyze HTML
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
		if err != nil {
			log.Printf("❌ Error parsing HTML: %v\n", err)
			continue
		}

		// Check page title
		title := doc.Find("title").Text()
		fmt.Printf("📄 Page Title: %s\n", title)

		// Check for Cloudflare
		if strings.Contains(strings.ToLower(title), "just a moment") {
			fmt.Println("⚠️  Cloudflare challenge still detected!")
		} else if strings.Contains(strings.ToLower(title), "attention required") {
			fmt.Println("⚠️  Cloudflare attention required!")
		} else {
			fmt.Println("✅ No obvious Cloudflare challenge in title")
		}

		// Search for product indicators
		fmt.Println("\n🔎 Searching for product content:")

		// Try various product selectors
		productSelectors := []string{
			".fs-product-card",
			".product-card",
			"[data-testid*='product']",
			".product-item",
			".product",
			".search-result",
			"[class*='Product']",
			"[class*='product']",
		}

		foundProducts := false
		for _, selector := range productSelectors {
			count := doc.Find(selector).Length()
			if count > 0 {
				fmt.Printf("   ✅ Found %d elements matching '%s'\n", count, selector)
				foundProducts = true
			}
		}

		if !foundProducts {
			fmt.Println("   ❌ No product containers found")
		}

		// Look for product names
		fmt.Println("\n🏷️  Looking for product names:")
		productNames := []string{}
		doc.Find("h1, h2, h3, h4, h5, h6, span, div").Each(func(i int, s *goquery.Selection) {
			text := strings.ToLower(strings.TrimSpace(s.Text()))
			if strings.Contains(text, "peanut") && len(text) < 100 && len(text) > 5 {
				if len(productNames) < 5 {
					productNames = append(productNames, s.Text())
				}
			}
		})

		if len(productNames) > 0 {
			for i, name := range productNames {
				fmt.Printf("   %d: %s\n", i+1, name)
			}
		} else {
			fmt.Println("   ❌ No product names containing 'peanut' found")
		}

		// Look for prices
		fmt.Println("\n💰 Looking for prices:")
		priceCount := 0
		doc.Find("[class*='price'], [data-testid*='price']").Each(func(i int, s *goquery.Selection) {
			if priceCount < 5 {
				text := strings.TrimSpace(s.Text())
				if text != "" {
					fmt.Printf("   %d: %s\n", priceCount+1, text)
					priceCount++
				}
			}
		})

		if priceCount == 0 {
			fmt.Println("   ❌ No prices found")
		}

		// Count images
		imageCount := doc.Find("img").Length()
		fmt.Printf("\n🖼️  Total images found: %d\n", imageCount)

		// Check for JavaScript frameworks
		fmt.Println("\n🔧 Checking for frameworks:")
		bodyHTML, _ := doc.Find("body").Html()
		if strings.Contains(bodyHTML, "ng-") || strings.Contains(bodyHTML, "ng-app") {
			fmt.Println("   ⚡ Angular detected (SPA - requires JS execution)")
		}
		if strings.Contains(bodyHTML, "react") || strings.Contains(bodyHTML, "_react") {
			fmt.Println("   ⚡ React detected (SPA - requires JS execution)")
		}
		if strings.Contains(bodyHTML, "vue") {
			fmt.Println("   ⚡ Vue detected (SPA - requires JS execution)")
		}

		fmt.Printf("\n💾 Saved HTML to: %s\n", site.filename)
		fmt.Printf("📏 HTML size: %d bytes\n", len(html))
		fmt.Println()
	}

	fmt.Println("======================================================================")
	fmt.Println("✅ Advanced stealth testing complete!")
	fmt.Println()
	fmt.Println("📊 Summary:")
	fmt.Println("   - If Cloudflare is still blocking: API access or residential proxies needed")
	fmt.Println("   - If pages load but no products: Site uses JavaScript rendering (SPA)")
	fmt.Println("   - Check HTML files in /tmp for detailed analysis")
}
