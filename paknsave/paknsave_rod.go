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

// ScrapePakNSave scrapes products from PakNSave using Rod + Stealth to bypass Cloudflare
// storeName is used to identify which specific store the products are from
func ScrapePakNSave(itemName string, storeName string, maxResults int) ([]models.Product, error) {
	// Launch browser with stealth
	browser := rod.New().MustConnect()
	defer browser.MustClose()

	page := stealth.MustPage(browser)

	// Build search URL
	searchQuery := strings.ReplaceAll(itemName, " ", "%20")
	searchURL := fmt.Sprintf("https://www.paknsave.co.nz/shop/search?q=%s", searchQuery)

	// Navigate
	err := page.Timeout(60 * time.Second).Navigate(searchURL)
	if err != nil {
		return nil, fmt.Errorf("navigation failed: %w", err)
	}

	// Wait for page to fully load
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

	// Extract products
	var products []models.Product

	doc.Find("[data-testid^='product-']").Each(func(i int, productCard *goquery.Selection) {
		if maxResults > 0 && len(products) >= maxResults {
			return
		}

		product := models.Product{}

		// Extract name
		titleElem := productCard.Find("[data-testid='product-title']").First()
		product.Name = strings.TrimSpace(titleElem.Text())

		if product.Name == "" {
			return // Skip if no name
		}

		// Extract price (dollars + cents combined)
		dollars := strings.TrimSpace(productCard.Find("[data-testid='price-dollars']").First().Text())
		cents := strings.TrimSpace(productCard.Find("[data-testid='price-cents']").First().Text())

		if dollars != "" && cents != "" {
			priceStr := dollars + "." + cents
			if price, err := strconv.ParseFloat(priceStr, 64); err == nil {
				product.Price = price
			}
		} else if dollars != "" {
			if price, err := strconv.ParseFloat(dollars, 64); err == nil {
				product.Price = price
			}
		}

		// Extract unit price
		unitPriceElem := productCard.Find("[data-testid='non-promo-unit-price']").First()
		if unitPriceElem.Length() > 0 {
			product.UnitPrice = strings.TrimSpace(unitPriceElem.Text())
		}

		// Extract size/description
		subtitleElem := productCard.Find("[data-testid='product-subtitle']").First()
		if subtitleElem.Length() > 0 {
			product.Size = strings.TrimSpace(subtitleElem.Text())
		}

		// Extract image URL
		img := productCard.Find("img").First()
		if imgSrc, exists := img.Attr("src"); exists {
			product.ProductImage = imgSrc
		}

		// Extract product URL
		link := productCard.Find("a").First()
		if href, exists := link.Attr("href"); exists {
			if !strings.HasPrefix(href, "http") {
				href = "https://www.paknsave.co.nz" + href
			}
			product.ProductURL = href
		}

		product.Availability = "In Stock" // Default - can be enhanced later

		products = append(products, product)
	})

	return products, nil
}
