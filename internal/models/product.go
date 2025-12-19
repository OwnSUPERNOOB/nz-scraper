package models

import "time"

// Product represents a scraped product with pricing history
type Product struct {
	ID                   string       `json:"id"`
	Name                 string       `json:"name"`
	Size                 string       `json:"size,omitempty"`
	CurrentPrice         float64      `json:"currentPrice"`
	LastUpdated          time.Time    `json:"lastUpdated"`
	LastChecked          time.Time    `json:"lastChecked"`
	PriceHistory         []DatedPrice `json:"priceHistory"`
	SourceSite           string       `json:"sourceSite"`
	Category             []string     `json:"category"`
	UnitPrice            float64      `json:"unitPrice,omitempty"`
	UnitName             string       `json:"unitName,omitempty"`
	OriginalUnitQuantity float64      `json:"originalUnitQuantity,omitempty"`
	IsOnSpecial          bool         `json:"isOnSpecial,omitempty"`
	ImageURL             string       `json:"imageUrl,omitempty"`
}

// DatedPrice represents a price at a specific date
type DatedPrice struct {
	Date  time.Time `json:"date"`
	Price float64   `json:"price"`
}

// CategorisedURL represents a URL with its associated categories and pagination
type CategorisedURL struct {
	URL        string   `json:"url"`
	Categories []string `json:"categories"`
}
