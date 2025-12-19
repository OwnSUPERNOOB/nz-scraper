package scraper

import (
	"context"
	"fmt"
	"time"

	"nz-store-scrape/internal/models"
)

// Store represents a supermarket store type
type Store string

const (
	StoreWoolworths Store = "woolworths"
	StorePaknsave   Store = "paknsave"
)

// UnifiedScraper can scrape multiple store types
type UnifiedScraper struct {
	woolworthsScraper *WoolworthsScraper
	headless          bool
	pageLoadDelay     time.Duration
}

// NewUnifiedScraper creates a scraper that can handle multiple stores
func NewUnifiedScraper(headless bool, pageLoadDelay time.Duration) (*UnifiedScraper, error) {
	woolworths, err := NewWoolworthsScraper(headless, pageLoadDelay)
	if err != nil {
		return nil, err
	}

	return &UnifiedScraper{
		woolworthsScraper: woolworths,
		headless:          headless,
		pageLoadDelay:     pageLoadDelay,
	}, nil
}

// Start initializes all scrapers
func (us *UnifiedScraper) Start(ctx context.Context) error {
	return us.woolworthsScraper.Start(ctx)
}

// Close shuts down all scrapers
func (us *UnifiedScraper) Close() error {
	return us.woolworthsScraper.Close()
}

// ScrapeStore scrapes a specific store
func (us *UnifiedScraper) ScrapeStore(ctx context.Context, store Store, urls []models.CategorisedURL) ([]models.Product, error) {
	switch store {
	case StoreWoolworths:
		return us.woolworthsScraper.ScrapeURLs(ctx, urls)
	case StorePaknsave:
		// TODO: Implement Pak'n Save scraper using same pattern
		return nil, fmt.Errorf("Pak'n Save scraper not yet implemented")
	default:
		return nil, fmt.Errorf("unknown store: %s", store)
	}
}

// ScrapeBothStores scrapes both Woolworths and Pak'n Save
func (us *UnifiedScraper) ScrapeBothStores(ctx context.Context, woolworthsURLs, paknsaveURLs []models.CategorisedURL) (woolworths, paknsave []models.Product, err error) {
	// Scrape Woolworths
	woolworths, err = us.ScrapeStore(ctx, StoreWoolworths, woolworthsURLs)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to scrape Woolworths: %w", err)
	}

	// Scrape Pak'n Save (when implemented)
	paknsave, err = us.ScrapeStore(ctx, StorePaknsave, paknsaveURLs)
	if err != nil {
		return woolworths, nil, fmt.Errorf("failed to scrape Pak'n Save: %w", err)
	}

	return woolworths, paknsave, nil
}
