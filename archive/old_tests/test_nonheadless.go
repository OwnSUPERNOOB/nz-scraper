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

func simpleStealthFetch(url string) (string, error) {
	// Use simpler approach - non-headless mode with display
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", false), // Try non-headless
		chromedp.Flag("disable-blink-features", "AutomationControlled"),
		chromedp.UserAgent("Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 45*time.Second)
	defer cancel()

	var html string
	err := chromedp.Run(ctx,
		chromedp.Navigate(url),
		chromedp.Sleep(15*time.Second),
		chromedp.OuterHTML("html", &html),
	)

	return html, err
}

func main() {
	fmt.Println("🧪 Simple Non-Headless Test")
	fmt.Println("=======================================================================")
	fmt.Println("Note: This will open visible browser windows")
	fmt.Println()

	// Test just one site first
	url := "https://www.paknsave.co.nz/shop/search?q=peanut+butter"
	fmt.Println("🔍 Testing PakNSave (non-headless mode)...")
	
	html, err := simpleStealthFetch(url)
	if err != nil {
		log.Fatalf("❌ Error: %v\n", err)
	}

	// Save and analyze
	filename := "/tmp/paknsave_nonheadless.html"
	os.WriteFile(filename, []byte(html), 0644)

	doc, _ := goquery.NewDocumentFromReader(strings.NewReader(html))
	title := doc.Find("title").Text()
	
	fmt.Printf("📄 Title: %s\n", title)
	fmt.Printf("📏 HTML size: %d bytes\n", len(html))
	fmt.Printf("💾 Saved to: %s\n", filename)

	if strings.Contains(strings.ToLower(title), "just a moment") {
		fmt.Println("\n⚠️  Still blocked by Cloudflare even in non-headless mode")
		fmt.Println("   This confirms Cloudflare's advanced detection capabilities")
	} else {
		fmt.Println("\n✅ Page loaded! Checking for products...")
		
		// Check for products
		productCount := doc.Find("[class*='product'], [data-testid*='product']").Length()
		fmt.Printf("   Found %d potential product elements\n", productCount)
	}
}
