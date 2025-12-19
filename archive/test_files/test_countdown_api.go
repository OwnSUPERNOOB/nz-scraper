package main

import (
	"fmt"
	"log"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/stealth"
)

func main() {
	fmt.Println("🔍 Countdown API Discovery Tool")
	fmt.Println("============================\n")

	// Launch browser with stealth
	l := launcher.New().Headless(true)
	defer l.Cleanup()
	url := l.MustLaunch()

	browser := rod.New().ControlURL(url).MustConnect()
	defer browser.MustClose()

	page := stealth.MustPage(browser)

	// Capture network traffic
	router := page.HijackRequests()
	defer router.Stop()

	apiCalls := []string{}
	
	router.MustAdd("*", func(ctx *rod.Hijack) {
		// Look for API calls
		reqURL := ctx.Request.URL().String()
		
		// Filter for likely product API endpoints
		if contains(reqURL, "/api/") || contains(reqURL, "/search") || contains(reqURL, "/products") || contains(reqURL, "graphql") {
			if !contains(reqURL, ".js") && !contains(reqURL, ".css") && !contains(reqURL, ".png") && !contains(reqURL, ".jpg") {
				fmt.Printf("📡 API Call: %s\n", reqURL)
				if ctx.Request.Method() == "POST" {
					fmt.Printf("   Body: %s\n", ctx.Request.Body())
				}
				apiCalls = append(apiCalls, reqURL)
			}
		}
		ctx.LoadResponse(nil, true)
	})

	go router.Run()

	// Navigate
	searchURL := "https://www.countdown.co.nz/shop/search?search=milk"
	fmt.Printf("🔍 Navigating to: %s\n\n", searchURL)

	err := page.Timeout(60 * time.Second).Navigate(searchURL)
	if err != nil {
		log.Fatal("Navigation failed:", err)
	}

	page.MustWaitLoad()
	time.Sleep(5 * time.Second)

	// Scroll
	fmt.Println("\n📜 Scrolling...")
	for i := 0; i < 3; i++ {
		page.Eval(`() => window.scrollBy(0, window.innerHeight)`)
		time.Sleep(1 * time.Second)
	}
	time.Sleep(3 * time.Second)

	fmt.Println("\n\n📋 Summary:")
	fmt.Printf("Found %d API calls\n", len(apiCalls))
	
	if len(apiCalls) > 0 {
		fmt.Println("\n🎯 Unique API endpoints:")
		unique := make(map[string]bool)
		for _, call := range apiCalls {
			if !unique[call] {
				fmt.Printf("  - %s\n", call)
				unique[call] = true
			}
		}
	}
}

func contains(str, substr string) bool {
	return len(str) >= len(substr) && (str == substr || findSubstring(str, substr))
}

func findSubstring(str, substr string) bool {
	for i := 0; i <= len(str)-len(substr); i++ {
		if str[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
