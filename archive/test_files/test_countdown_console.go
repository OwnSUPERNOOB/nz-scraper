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
	fmt.Println("🔍 Countdown Console Debug Test")
	fmt.Println("Capturing console messages to debug app loading")
	fmt.Println("================================================\n")

	// Launch browser
	l := launcher.New().Headless(true)
	defer l.Cleanup()
	url := l.MustLaunch()

	browser := rod.New().ControlURL(url).MustConnect()
	defer browser.MustClose()

	page := stealth.MustPage(browser)

	// Listen to console messages
	go page.EachEvent(func(e *proto.RuntimeConsoleAPICalled) {
		fmt.Printf("🖥️  Console [%s]: %d args\n", e.Type, len(e.Args))
	})()

	// Listen to JavaScript exceptions
	go page.EachEvent(func(e *proto.RuntimeExceptionThrown) {
		fmt.Printf("❌ JS Error: %s\n", e.ExceptionDetails.Text)
		if e.ExceptionDetails.Exception != nil {
			fmt.Printf("   Type: %s\n", e.ExceptionDetails.Exception.Type)
		}
	})()

	searchURL := "https://www.woolworths.co.nz/shop/search?search=milk"
	fmt.Printf("🔍 Navigating to: %s\n\n", searchURL)

	err := page.Timeout(120 * time.Second).Navigate(searchURL)
	if err != nil {
		log.Fatal("Navigation failed:", err)
	}

	page.MustWaitLoad()
	fmt.Println("\n✅ Page loaded")

	// Wait for network idle
	fmt.Println("⏳ Waiting for network idle...")
	page.MustWaitIdle()
	fmt.Println("✅ Network idle")

	// Wait for app to initialize
	fmt.Println("\n⏳ Waiting 15 seconds for app to initialize...")
	time.Sleep(15 * time.Second)

	// Check the page
	html, _ := page.HTML()
	doc, _ := goquery.NewDocumentFromReader(strings.NewReader(html))

	// Check for error messages
	fmt.Println("\n🔍 Checking for errors in HTML...")
	if strings.Contains(html, "errorCode") {
		fmt.Println("❌ Found error codes in HTML")
		
		// Extract error details
		start := strings.Index(html, "errorCode")
		if start != -1 {
			snippet := html[start:min(start+200, len(html))]
			fmt.Printf("   Error snippet: %s\n", snippet)
		}
	}

	// Check if there's a cdx-not-found-error element
	notFoundCount := doc.Find("cdx-not-found-error").Length()
	if notFoundCount > 0 {
		fmt.Printf("❌ Found %d not-found-error elements\n", notFoundCount)
	}

	// Try to find the main app element
	appElements := doc.Find("[ng-version]")
	fmt.Printf("\n📊 Found %d Angular app elements\n", appElements.Length())

	// Check body classes
	bodyClass, _ := doc.Find("body").Attr("class")
	fmt.Printf("📄 Body classes: %s\n", bodyClass)

	// Save for inspection
	os.WriteFile("/tmp/countdown_console.html", []byte(html), 0644)
	fmt.Println("\n💾 Saved HTML to /tmp/countdown_console.html")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
