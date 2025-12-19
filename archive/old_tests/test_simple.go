package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/chromedp/chromedp"
)

func main() {
	fmt.Println("🧪 Simple Browser Test")
	fmt.Println("========================================")

	testURL := "https://www.google.com"
	
	fmt.Printf("\n🔍 Testing basic navigation to: %s\n", testURL)
	
	html, err := simpleFetch(testURL)
	if err != nil {
		log.Fatalf("❌ Error: %v\n", err)
	}
	
	fmt.Printf("✅ Success! Page loaded (%d bytes)\n", len(html))
	fmt.Printf("📄 Title found: %t\n", len(html) > 0)
	
	// Save HTML
	os.WriteFile("/tmp/google_test.html", []byte(html), 0644)
	fmt.Println("💾 Saved to: /tmp/google_test.html")
	
	fmt.Println("\n========================================")
	fmt.Println("Now testing PakNSave...")
	
	paknsaveURL := "https://www.paknsave.co.nz/shop/search?q=milk"
	fmt.Printf("\n🔍 Testing: %s\n", paknsaveURL)
	
	html, err = simpleFetch(paknsaveURL)
	if err != nil {
		log.Printf("❌ Error: %v\n", err)
	} else {
		fmt.Printf("✅ Success! Page loaded (%d bytes)\n", len(html))
		os.WriteFile("/tmp/paknsave_simple_test.html", []byte(html), 0644)
		fmt.Println("💾 Saved to: /tmp/paknsave_simple_test.html")
		
		// Check for Cloudflare
		if contains(html, "Just a moment") {
			fmt.Println("⚠️  Cloudflare challenge detected!")
		} else if contains(html, "product") {
			fmt.Println("✅ Looks like product page loaded!")
		} else {
			fmt.Println("❓ Unknown page content")
		}
	}
}

func simpleFetch(url string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	// Very basic options - old headless
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", false),
		chromedp.Flag("no-sandbox", true),
	)

	allocCtx, allocCancel := chromedp.NewExecAllocator(ctx, opts...)
	defer allocCancel()

	taskCtx, taskCancel := chromedp.NewContext(allocCtx)
	defer taskCancel()

	var html string
	err := chromedp.Run(taskCtx,
		chromedp.Navigate(url),
		chromedp.Sleep(10*time.Second),
		chromedp.OuterHTML("html", &html),
	)

	return html, err
}

func contains(s, substr string) bool {
	return len(s) > 0 && len(substr) > 0 && (len(s) >= len(substr)) && 
		(s == substr || len(s) > len(substr) && stringContains(s, substr))
}

func stringContains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
