package scraper

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/stealth"

	"nz-store-scrape/internal/models"
	"nz-store-scrape/internal/utils"
)

// WoolworthsScraper handles scraping Woolworths NZ website
type WoolworthsScraper struct {
	browser       *rod.Browser
	pageLoadDelay time.Duration
	headless      bool
	storeName     string
}

// NewWoolworthsScraper creates a new scraper instance
func NewWoolworthsScraper(headless bool, pageLoadDelay time.Duration) (*WoolworthsScraper, error) {
	return &WoolworthsScraper{
		headless:      headless,
		pageLoadDelay: pageLoadDelay,
		storeName:     "",
	}, nil
}

// Start initializes the browser
func (ws *WoolworthsScraper) Start(ctx context.Context) error {
	utils.Log(utils.ColorYellow, "Launching Browser...")

	// Launch browser
	l := launcher.New().
		Headless(ws.headless).
		Devtools(false)

	url, err := l.Launch()
	if err != nil {
		return fmt.Errorf("failed to launch browser: %w", err)
	}

	// Create browser with stealth mode
	ws.browser = rod.New().
		ControlURL(url).
		MustConnect()

	return nil
}

// Close shuts down the browser
func (ws *WoolworthsScraper) Close() error {
	if ws.browser != nil {
		return ws.browser.Close()
	}
	return nil
}

// ScrapeURLs scrapes multiple URLs and returns all products
func (ws *WoolworthsScraper) ScrapeURLs(ctx context.Context, urls []models.CategorisedURL) ([]models.Product, error) {
	var allProducts []models.Product

	utils.Log(utils.ColorYellow, fmt.Sprintf("%d pages to be scraped with %s delay between scrapes",
		len(urls), ws.pageLoadDelay))

	for i, catURL := range urls {
		utils.Log(utils.ColorYellow, fmt.Sprintf("\n[%d/%d] %s", i+1, len(urls), catURL.URL))

		products, err := ws.scrapePage(ctx, catURL)
		if err != nil {
			utils.LogError(fmt.Sprintf("Error scraping %s: %v", catURL.URL, err))
			continue
		}

		utils.Log(utils.ColorBlue, fmt.Sprintf("%d products found", len(products)))
		allProducts = append(allProducts, products...)

		// Delay between page loads
		if i < len(urls)-1 {
			time.Sleep(ws.pageLoadDelay)
		}
	}

	return allProducts, nil
}

// scrapePage scrapes a single page URL
func (ws *WoolworthsScraper) scrapePage(ctx context.Context, catURL models.CategorisedURL) ([]models.Product, error) {
	page := stealth.MustPage(ws.browser)
	defer page.Close()

	// Navigate with retries
	maxRetries := 3
	var err error
	for retry := 0; retry < maxRetries; retry++ {
		if retry > 0 {
			utils.Log(utils.ColorYellow, fmt.Sprintf("Retry %d/%d for %s", retry, maxRetries, catURL.URL))
			time.Sleep(2 * time.Second)
		}

		err = page.Timeout(15 * time.Second).Navigate(catURL.URL)
		if err == nil {
			// Wait for product-price h3 element to load
			err = page.Timeout(8 * time.Second).WaitLoad()
			if err == nil {
				break
			}
		}
	}

	if err != nil {
		return nil, fmt.Errorf("failed to load page after %d retries: %w", maxRetries, err)
	}

	// Simulate scrolling to trigger lazy loading
	for i := 0; i < 5; i++ {
		page.MustWaitIdle()
		page.MustElement("body").MustType(input.PageDown)
		time.Sleep(time.Duration(500+i*200) * time.Millisecond)
	}

	// Wait for network idle
	page.MustWaitIdle()
	time.Sleep(2 * time.Second)

	// Get page HTML
	html, err := page.HTML()
	if err != nil {
		return nil, fmt.Errorf("failed to get page HTML: %w", err)
	}

	// Parse with goquery
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	// Find all product entries
	var products []models.Product
	doc.Find("cdx-card product-stamp-grid div.product-entry").Each(func(i int, s *goquery.Selection) {
		// Filter out advertisement entries
		isAd := s.Closest("div.carousel-track").Length() > 0
		if isAd {
			return
		}

		product, err := ws.parseProductElement(s, catURL.Categories)
		if err != nil {
			utils.LogError(fmt.Sprintf("Failed to parse product: %v", err))
			return
		}

		if product != nil && ws.validateProduct(product) {
			products = append(products, *product)
		}
	})

	return products, nil
}

// parseProductElement extracts product data from HTML element
func (ws *WoolworthsScraper) parseProductElement(s *goquery.Selection, categories []string) (*models.Product, error) {
	// Find h3 tag with id containing "-title"
	h3 := s.Find("h3[id*='-title']").First()
	if h3.Length() == 0 {
		return nil, fmt.Errorf("product title h3 not found")
	}

	// Extract product ID from h3 id attribute
	h3ID, exists := h3.Attr("id")
	if !exists {
		return nil, fmt.Errorf("h3 id attribute not found")
	}

	// Remove non-numbers to get ID
	re := regexp.MustCompile(`\d+`)
	idMatches := re.FindAllString(h3ID, -1)
	if len(idMatches) == 0 {
		return nil, fmt.Errorf("could not extract product ID from %s", h3ID)
	}
	productID := strings.Join(idMatches, "")

	// Extract name and size from h3 text
	rawNameAndSize := strings.TrimSpace(h3.Text())
	rawNameAndSize = strings.ToLower(rawNameAndSize)
	rawNameAndSize = strings.ReplaceAll(rawNameAndSize, "  ", " ")
	rawNameAndSize = strings.ReplaceAll(rawNameAndSize, "fresh fruit", "")
	rawNameAndSize = strings.ReplaceAll(rawNameAndSize, "fresh vegetable", "")
	rawNameAndSize = strings.TrimSpace(rawNameAndSize)

	// Try to extract size using regex
	sizeRegex := regexp.MustCompile(`(tray\s\d+)|(\d+(\.\d+)?(\-\d+\.\d+)?\s?(g|kg|l|ml|pack))\b`)
	sizeMatches := sizeRegex.FindStringSubmatch(rawNameAndSize)

	var name, size string
	if len(sizeMatches) == 0 {
		name = utils.ToTitleCase(rawNameAndSize)
		size = ""
	} else {
		sizeIndex := strings.Index(rawNameAndSize, sizeMatches[0])
		name = utils.ToTitleCase(rawNameAndSize[:sizeIndex])
		name = strings.TrimSpace(name)

		size = strings.TrimSpace(rawNameAndSize[sizeIndex:])
		// Capitalize L for litres
		size = strings.ReplaceAll(size, "l", "L")
		size = strings.ReplaceAll(size, "tray", "Tray")
	}

	// Extract price
	dollarStr := strings.TrimSpace(s.Find("product-price div h3 em").Text())
	centStr := strings.TrimSpace(s.Find("product-price div h3 span").Text())

	// Check if kg unit is in cent string
	if strings.Contains(centStr, "kg") {
		size = "per kg"
	}

	// Remove non-digit characters from cent string
	centStr = regexp.MustCompile(`\D`).ReplaceAllString(centStr, "")

	// Combine dollars and cents
	priceStr := dollarStr + "." + centStr
	price, err := strconv.ParseFloat(priceStr, 64)
	if err != nil {
		return nil, fmt.Errorf("failed to parse price: %w", err)
	}

	// Create product
	now := time.Now()
	now = time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), 0, 0, 0, now.Location())

	product := &models.Product{
		ID:           productID,
		Name:         name,
		Size:         size,
		CurrentPrice: price,
		LastUpdated:  now,
		LastChecked:  now,
		PriceHistory: []models.DatedPrice{
			{Date: now, Price: price},
		},
		SourceSite: "woolworths.co.nz",
		Category:   categories,
	}

	// Extract unit price if available
	cupPriceText := strings.TrimSpace(s.Find("span.cupPrice").Text())
	if cupPriceText != "" {
		ws.parseUnitPrice(product, cupPriceText)
	}

	return product, nil
}

// parseUnitPrice extracts and normalizes unit pricing
func (ws *WoolworthsScraper) parseUnitPrice(product *models.Product, cupPriceText string) {
	// Format: $2.52 / 100mL
	parts := strings.Split(cupPriceText, "/")
	if len(parts) != 2 {
		return
	}

	// Extract unit price
	unitPriceStr := strings.TrimSpace(parts[0])
	unitPriceStr = strings.ReplaceAll(unitPriceStr, "$", "")
	unitPrice, err := strconv.ParseFloat(unitPriceStr, 64)
	if err != nil {
		return
	}

	// Extract amount and unit
	amountAndUnit := strings.TrimSpace(parts[1])

	// Parse amount
	amountRegex := regexp.MustCompile(`\d+`)
	amountMatches := amountRegex.FindString(amountAndUnit)
	amount, err := strconv.ParseFloat(amountMatches, 64)
	if err != nil {
		return
	}

	// Extract unit
	unitRegex := regexp.MustCompile(`\w+`)
	unitMatches := unitRegex.FindAllString(amountAndUnit, -1)
	if len(unitMatches) == 0 {
		return
	}
	unit := unitMatches[0]

	// Normalize units to kg or L
	if amountAndUnit == "100g" {
		amount *= 10
		unitPrice *= 10
		unit = "kg"
	} else if amountAndUnit == "100mL" {
		amount *= 10
		unitPrice *= 10
		unit = "L"
	}

	// Cleanup 1kg to just kg, 1L to just L
	unit = strings.ReplaceAll(unit, "1kg", "kg")
	unit = strings.ReplaceAll(unit, "1L", "L")

	product.UnitPrice = unitPrice
	product.UnitName = unit
	product.OriginalUnitQuantity = amount
}

// validateProduct checks if product has valid data
func (ws *WoolworthsScraper) validateProduct(product *models.Product) bool {
	if product == nil {
		return false
	}

	// Check for price placeholders in name
	if regexp.MustCompile(`\$\s\d+`).MatchString(product.Name) {
		return false
	}

	// Name length
	if len(product.Name) < 4 || len(product.Name) > 100 {
		return false
	}

	// ID length
	if len(product.ID) < 2 || len(product.ID) > 20 {
		return false
	}

	// Price validation
	if product.CurrentPrice <= 0 ||
		math.IsNaN(product.CurrentPrice) ||
		math.IsInf(product.CurrentPrice, 0) ||
		product.CurrentPrice > 999 {
		return false
	}

	return true
}
