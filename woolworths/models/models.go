package models

import "fmt"

// Product represents a single product item
type Product struct {
Name         string  `json:"name"`
Price        float64 `json:"price"`
Size         string  `json:"size"`
UnitPrice    string  `json:"unit_price"`
Availability string  `json:"availability"`
ProductImage string  `json:"product_image"`
ProductURL   string  `json:"product_url"`
}

// ProductComparison shows a product's prices across different store locations
type ProductComparison struct {
ProductName  string           `json:"product_name"`
Size         string           `json:"size"`
StorePrices  []StorePriceInfo `json:"store_prices"`
LowestPrice  *StorePriceInfo  `json:"lowest_price"`
ProductImage string           `json:"product_image"`
}

// StorePriceInfo contains price information for a specific store location
type StorePriceInfo struct {
StoreName    string  `json:"store_name"`
StoreAddress string  `json:"store_address"`
Distance     string  `json:"distance_km"`
Price        float64 `json:"price"`
UnitPrice    string  `json:"unit_price"`
ProductURL   string  `json:"product_url"`
}

// Store represents a store with its products
type Store struct {
StoreName    string    `json:"store_name"`
StoreAddress string    `json:"store_address"`
Distance     string    `json:"distance"`
Products     []Product `json:"products"`
}

// CompanyResults represents all stores for a single company
type CompanyResults struct {
CompanyName string  `json:"company_name"`
Stores      []Store `json:"stores"`
}

// SearchResponse is the main API response
type SearchResponse struct {
Location           string              `json:"location"`
ItemName           string              `json:"item_name"`
ProductComparisons []ProductComparison `json:"product_comparisons"`
Results            []CompanyResults    `json:"results"`
}

// SearchRequest represents the API request payload
type SearchRequest struct {
Location  string  `json:"location"`
Latitude  float64 `json:"latitude"`
Longitude float64 `json:"longitude"`
ItemName  string  `json:"item_name" binding:"required"`
}

// GetCoordinates returns the latitude and longitude from the request
func (r *SearchRequest) GetCoordinates() (lat, lon float64, err error) {
if r.Latitude != 0 && r.Longitude != 0 {
return r.Latitude, r.Longitude, nil
}

if r.Location != "" {
return 0, 0, fmt.Errorf("location geocoding not yet implemented - please provide latitude and longitude")
}

return 0, 0, fmt.Errorf("either location name or coordinates required")
}
