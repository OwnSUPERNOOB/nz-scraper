package scrapers

import (
	"fmt"
	"nz-store-scrape/models"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/go-rod/rod"
	"github.com/go-rod/stealth"
)

// ScrapeCountdown scrapes products from Countdown using Rod + Stealth to bypass Cloudflare
// storeName is used to identify which specific store the products are from
func ScrapeCountdown(itemName string, storeName string, maxResults int) ([]models.Product, error) {
	// Launch browser with stealth
	browser := rod.New().MustConnect()
	defer browser.MustClose()

	page := stealth.MustPage(browser)

	// Navigate to search URL
	err = page.Navigate(fmt.Sprintf("https://www.countdown.co.nz/shop/search?search=%s", url.QueryEscape(query)))
	if err != nil {
		return nil, fmt.Errorf("failed to navigate: %w", err)
	}

	// Wait for page to load and JavaScript to execute
	page.MustWaitStable()
	
	// Wait for network idle - important for SPA
	time.Sleep(3 * time.Second)
	
	// Scroll down to trigger lazy loading
	page.MustEval(`window.scrollTo(0, document.body.scrollHeight)`)
	time.Sleep(2 * time.Second)
	
	// Scroll back up
	page.MustEval(`window.scrollTo(0, 0)`)
	time.Sleep(3 * time.Second)	// Wait for page to fully load
	page.MustWaitLoad()
	time.Sleep(3 * time.Second)

	// Scroll to trigger lazy loading
	for i := 0; i < 3; i++ {
		page.Eval(`() => window.scrollBy(0, window.innerHeight)`)
		time.Sleep(1 * time.Second)
	}

	// Final wait for prices to render
	time.Sleep(5 * time.Second)

	// Extract HTML
	html, err := page.HTML()
	if err != nil {
		return nil, fmt.Errorf("failed to get HTML: %w", err)
	}

	// Parse HTML
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	// Extract products - Countdown might use different selectors
	var products []models.Product

	// Common product card selectors for Countdown
	// Try multiple possible selectors as Countdown structure may vary
	productSelectors := []string{
		"[data-testid='product-card']",
		"[data-type='product-tile']",
		".product-item",
		".product-card",
		"article[class*='product']",
	}

	var foundProducts *goquery.Selection
	for _, selector := range productSelectors {
		foundProducts = doc.Find(selector)
		if foundProducts.Length() > 0 {
			break
		}
	}

	if foundProducts == nil || foundProducts.Length() == 0 {
		return nil, fmt.Errorf("no products found - selectors may need updating")
	}

	foundProducts.Each(func(i int, productCard *goquery.Selection) {
		if maxResults > 0 && len(products) >= maxResults {
			return
		}

		product := models.Product{}

		// Extract name - try multiple selectors
		nameSelectors := []string{
			"[data-testid='product-title']",
			"h3",
			".product-title",
			"[class*='product-name']",
		}
		
		for _, selector := range nameSelectors {
			nameElem := productCard.Find(selector).First()
			if nameElem.Length() > 0 {
				product.Name = strings.TrimSpace(nameElem.Text())
				if product.Name != "" {
					break
				}
			}
		}

		if product.Name == "" {
			return // Skip if no name found
		}

		// Extract price - Countdown might use different structure
		// Try dollars + cents format first (like PakNSave)
		dollars := strings.TrimSpace(productCard.Find("[data-testid='price-dollars'], .price-dollars, .dollar").First().Text())
		cents := strings.TrimSpace(productCard.Find("[data-testid='price-cents'], .price-cents, .cents").First().Text())

		if dollars != "" && cents != "" {
			priceStr := dollars + "." + cents
			if price, err := strconv.ParseFloat(priceStr, 64); err == nil {
				product.Price = price
			}
		} else {
			// Try single price element
			priceSelectors := []string{
				"[data-testid='price']",
				".price",
				"[class*='price']",
			}
			
			for _, selector := range priceSelectors {
				priceElem := productCard.Find(selector).First()
				if priceElem.Length() > 0 {
					priceText := strings.TrimSpace(priceElem.Text())
					// Remove $ and parse
					priceText = strings.ReplaceAll(priceText, "$", "")
					priceText = strings.ReplaceAll(priceText, ",", "")
					priceText = strings.Fields(priceText)[0] // Take first number
					
					if price, err := strconv.ParseFloat(priceText, 64); err == nil {
						product.Price = price
						break
					}
				}
			}
		}

		// Extract unit price
		unitPriceSelectors := []string{
			"[data-testid='unit-price']",
			".unit-price",
			"[class*='unit-price']",
		}
		
		for _, selector := range unitPriceSelectors {
			unitPriceElem := productCard.Find(selector).First()
			if unitPriceElem.Length() > 0 {
				product.UnitPrice = strings.TrimSpace(unitPriceElem.Text())
				if product.UnitPrice != "" {
					break
				}
			}
		}

		// Extract size/description
		sizeSelectors := []string{
			"[data-testid='product-subtitle']",
			".product-size",
			"[class*='size']",
		}
		
		for _, selector := range sizeSelectors {
			sizeElem := productCard.Find(selector).First()
			if sizeElem.Length() > 0 {
				product.Size = strings.TrimSpace(sizeElem.Text())
				if product.Size != "" {
					break
				}
			}
		}

		// Extract image URL
		img := productCard.Find("img").First()
		if imgSrc, exists := img.Attr("src"); exists {
			product.ProductImage = imgSrc
		} else if imgSrc, exists := img.Attr("data-src"); exists {
			product.ProductImage = imgSrc
		}

		// Extract product URL
		link := productCard.Find("a").First()
		if href, exists := link.Attr("href"); exists {
			if !strings.HasPrefix(href, "http") {
				href = "https://www.countdown.co.nz" + href
			}
			product.ProductURL = href
		}

		product.Availability = "In Stock"

		products = append(products, product)
	})

	return products, nil
}
