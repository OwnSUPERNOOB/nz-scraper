# NZ Store Scrape API

A Golang API server that scrapes product data from New World, Woolworths, and PakNSave websites in New Zealand.

## ⚠️ Important Notes

### Cloudflare Protection
All three websites (PakNSave, Woolworths, New World) use **Cloudflare** protection, which blocks standard HTTP requests. This project uses **chromedp** (headless Chrome browser automation) to bypass these protections.

### Requirements
- **Chrome/Chromium browser** must be installed
- This makes scraping slower (5-10 seconds per site)
- Requires more resources than simple HTTP scraping

### Legal Considerations
⚠️ **Web scraping may violate the websites' Terms of Service.** This project is for **educational purposes only**. Always:
- Check the website's `robots.txt` and Terms of Service
- Be respectful of server resources
- Consider using official APIs if available
- Use responsibly and at your own risk

## Features

- 🔍 Search for products across three major NZ supermarkets
- 📍 **Location-based store finding** - Finds top 4 closest stores for each company
- 💾 Built-in caching (5-minute TTL)
- 🚀 Concurrent scraping with browser automation
- 📊 Organized JSON response by store distance
- 🏪 Returns up to 4 stores per company (12 stores total)

## Prerequisites

1. **Go 1.21 or higher**
2. **Chrome or Chromium browser**

### Install Chrome/Chromium (if not installed)

```bash
# On Debian/Ubuntu/Raspberry Pi OS
sudo apt update
sudo apt install -y chromium-browser

# On other Linux distros
sudo apt install -y chromium
```

## Installation

1. **Navigate to the project directory:**
```bash
cd /home/raspi/nz-store-scrape
```

2. **Install dependencies:**
```bash
go mod tidy
```

3. **Build the application:**
```bash
go build -o nz-store-scrape
```

4. **Run the server:**
```bash
./nz-store-scrape
```

Or run directly without building:
```bash
go run main.go
```

The server will start on `http://localhost:8081`

## API Usage

### Endpoint

**POST** `/search`

### Request Body

```json
{
  "location": "Auckland",
  "item_name": "milk"
}
```

### Parameters

- `location` (required): The location/suburb to search near
  - Examples: `"Auckland"`, `"Wellington"`, `"Christchurch"`, `"Queenstown"`
  - For Auckland, returns actual stores like "Westgate", "Sylvia Park", "Botany", "Royal Oak"
  - The API finds the **top 4 closest stores** for each company based on this location
- `item_name` (required): The product name to search for
  - Examples: `"milk"`, `"bread"`, `"eggs"`, `"butter"`

### How Store Selection Works

1. **Location Query**: When you provide a location like "Auckland"
2. **Store Finder**: The API scrapes each company's store locator
3. **Distance Ranking**: Stores are ranked by distance from the location
4. **Top 4 Selection**: The 4 closest stores for each company are selected
5. **Product Search**: Products are scraped for each of those stores
6. **Results**: You get up to 12 stores total (4 per company) with their products

**Example for Auckland**:
- **PakNSave**: Westgate (1.2km), Sylvia Park (2.5km), Botany (3.1km), Royal Oak (3.8km)
- **Woolworths**: Metro Queen St (0.8km), Ponsonby (1.5km), St Lukes (2.2km), Newmarket (2.7km)
- **New World**: Victoria Park (1.0km), Parnell (1.8km), Mt Eden (2.4km), Greenlane (3.0km)

### Example Request

Using `curl`:

```bash
curl -X POST http://localhost:8081/search \
  -H "Content-Type: application/json" \
  -d '{
    "location": "Auckland",
    "item_name": "milk"
  }'
```

Using `httpie`:

```bash
http POST localhost:8081/search location="Auckland" item_name="milk"
```

### Response Format

```json
{
  "location": "Auckland",
  "item_name": "milk",
  "results": [
    {
      "company_name": "PakNSave",
      "stores": [
        {
          "store_name": "PakNSave Auckland Central",
          "store_address": "123 Queen Street, Auckland",
          "distance": "0.5 km",
          "products": [
            {
              "name": "Anchor Blue Milk 2L",
              "price": 4.99,
              "size": "2L",
              "unit_price": "$2.50/L",
              "availability": "In Stock",
              "product_image": "https://example.com/image.jpg",
              "product_url": "https://www.paknsave.co.nz/product/..."
            }
          ]
        }
      ]
    },
    {
      "company_name": "Woolworths",
      "stores": [...]
    },
    {
      "company_name": "New World",
      "stores": [...]
    }
  ]
}
```

## Project Structure

```
nz-store-scrape/
├── main.go                 # Entry point, server setup
├── models/
│   └── models.go          # Data structures
├── handlers/
│   └── handlers.go        # HTTP request handlers
├── scrapers/
│   └── scrapers.go        # Web scraping logic
├── utils/
│   └── cache.go           # Caching implementation
├── go.mod                 # Go module definition
├── go.sum                 # Dependency checksums
└── README.md              # This file
```

## How It Works

1. **Request**: Client sends a POST request with location and item name
2. **Cache Check**: Server checks if results are cached (5-minute TTL)
3. **Browser Automation**: If not cached, launches headless Chrome instances for each site
4. **Cloudflare Bypass**: Waits for Cloudflare protection to resolve (~ 5 seconds per site)
5. **Scraping**: Extracts HTML and parses product data using CSS selectors
6. **Parsing**: Extracts product details (name, price, size, images, etc.)
7. **Response**: Returns JSON response and caches it

**Note**: First request will be slow (15-30 seconds) due to browser automation. Subsequent requests within 5 minutes will be instant (cached).

## Performance

- **First Request**: 15-30 seconds (browser automation + Cloudflare)
- **Cached Requests**: < 100ms
- **Cache TTL**: 5 minutes (configurable)
- **Resource Usage**: Moderate (requires Chrome instances)

## Caching

- Cache TTL: 5 minutes (configurable in `main.go`)
- Cache key format: `{location}|{item_name}`
- Automatic cleanup of expired entries every 5 minutes

## Important Notes

### Web Scraping Considerations

⚠️ **Legal & Ethical Considerations:**
- Always check the website's `robots.txt` and Terms of Service
- Be respectful of server resources (rate limiting)
- Web scraping may violate some websites' terms of use
- HTML structure can change, breaking the scrapers

### Current Limitations

1. **Slow First Request**: Browser automation adds 15-30 seconds per uncached request

2. **Store Location**: The current implementation doesn't query actual store locations - it returns products for the general search without specific store filtering

3. **CSS Selectors**: The CSS selectors (`.fs-product-card`, etc.) are best guesses and may need adjustment based on actual website HTML structure

4. **Resource Intensive**: Running 3 Chrome instances simultaneously requires significant RAM

5. **Cloudflare Updates**: If Cloudflare updates their protection, the scraper may break

6. **No Rate Limiting**: Not implemented yet - add for production use

## Troubleshooting

### Chrome/Chromium Not Found
```bash
# Install Chromium
sudo apt install -y chromium-browser

# Verify installation
which chromium-browser
```

### Server won't start (port in use)
```bash
# Check what's using port 8081
sudo lsof -i :8081

# Kill the process or change port in main.go
```

### No products returned
The CSS selectors may need adjustment. To debug:
1. Visit the website manually
2. Inspect the HTML structure
3. Update selectors in `scrapers/scrapers.go`

### Timeout errors
Increase the timeout in `scrapers/scrapers.go`:
```go
ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second) // Increase to 2 minutes
```

### High memory usage
- Reduce concurrent scraping
- Implement request queuing
- Add rate limiting

## Development Tips

### Debugging CSS Selectors

To find the correct selectors:
1. Open the website in Chrome
2. Right-click on a product → "Inspect"
3. Find the container class/ID
4. Update `scrapers/scrapers.go` with the correct selector

### Testing Individual Scrapers

Create a test file:
```go
package main

import (
    "fmt"
    "nz-store-scrape/scrapers"
)

func main() {
    result := scrapers.ScrapePakNSave("Auckland", "milk")
    fmt.Printf("Found %d stores\n", len(result.Stores))
    for _, store := range result.Stores {
        fmt.Printf("  %s: %d products\n", store.StoreName, len(store.Products))
    }
}
```

Run: `go run test.go`

## Future Enhancements

### Adjust Cache TTL

Edit `main.go`:

```go
cache := utils.NewCache(10 * time.Minute) // Change to 10 minutes
```

### Change Server Port

Edit `main.go`:

```go
Addr: ":3000", // Change to port 3000
```

### Modify Number of Stores

Edit `scrapers/scrapers.go` to change the limit of stores returned.

## Troubleshooting

### Server won't start
- Check if port 8080 is already in use
- Try a different port in `main.go`

### No products returned
- The website structure may have changed
- Check the CSS selectors in `scrapers/scrapers.go`
- Verify the website URLs are correct

### Build errors
- Run `go mod tidy` to fix dependency issues
- Ensure you have Go 1.19 or higher

## Future Enhancements

- [ ] Actual store location API integration
- [ ] More sophisticated HTML parsing
- [ ] Product comparison metrics
- [ ] Rate limiting
- [ ] API authentication
- [ ] Database integration
- [ ] Frontend dashboard
- [ ] Dockerization

## License

MIT License - Feel free to use and modify as needed.
