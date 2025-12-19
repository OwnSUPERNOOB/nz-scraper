# Countdown/Woolworths NZ Scraper - Bot Detection Issue

## Problem Discovered

The Woolworths NZ website (formerly Countdown) has **advanced bot detection** that prevents scraping via browser automation:

1. ✅ **Cloudflare bypass works** - We successfully bypass Cloudflare Turnstile
2. ✅ **Page loads** - The 446KB HTML framework loads completely
3. ❌ **Angular app doesn't initialize** - Error: `"App not loaded"` (error code 500)
4. ❌ **No product data** - Products are loaded via API but app detects automation

## Evidence

```
errorCode: 500,
status: 'Fail',
errorMessage: 'App not loaded',
```

This appears in the HTML when Angular detects automated browsers, even with:
- Rod + Stealth mode
- webdriver property hidden
- Custom user agents
- Chrome runtime object injection

## Recommended Solution

**Switch from browser automation to direct API calls:**

### Step 1: Find the Product API Endpoint

Using browser DevTools on a real browser:
1. Open https://www.woolworths.co.nz/shop/browse/specials
2. Open DevTools → Network tab
3. Filter by XHR/Fetch
4. Look for API calls containing product data (likely `/api/v1/products` or similar)
5. Examine the request headers, especially:
   - Authorization tokens
   - API keys
   - Required headers

### Step 2: Implement Direct HTTP Requests

Once the API endpoint is found, create a Go scraper that:
1. Makes direct HTTP requests to the API
2. Includes proper headers (User-Agent, Accept, etc.)
3. Handles authentication if required
4. Parses JSON response instead of HTML

### Example Structure:

```go
package main

import (
    "encoding/json"
    "net/http"
)

type Product struct {
    Name    string  `json:"name"`
    Price   float64 `json:"price"`
    Special bool    `json:"onSpecial"`
    // ... other fields
}

func scrapeProducts() ([]Product, error) {
    client := &http.Client{}
    req, _ := http.NewRequest("GET", "https://www.woolworths.co.nz/api/v1/products/search?query=specials", nil)
    
    // Add required headers
    req.Header.Set("User-Agent", "Mozilla/5.0 ...")
    req.Header.Set("Accept", "application/json")
    // Add any auth tokens if needed
    
    resp, err := client.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    var products []Product
    json.NewDecoder(resp.Body).Decode(&products)
    
    return products, nil
}
```

## Alternative: Use a Real Browser Pool

If API approach isn't feasible:
- Use residential proxies
- Rotate browser fingerprints
- Add human-like delays and mouse movements
- Consider using Puppeteer Extra with stealth plugin (though we're on ARM64)

## Next Steps

1. **Manual investigation needed:** Open the site in a real browser and inspect network traffic
2. **Document the API:** Find endpoints, auth requirements, rate limits
3. **Implement HTTP-based scraper:** Much faster and more reliable than browser automation
4. **Test thoroughly:** Ensure we handle rate limiting and errors gracefully

## Files Created During Investigation

- `test_countdown_wait.go` - Initial wait strategy
- `test_countdown_network.go` - Network monitoring
- `test_countdown_stable.go` - DOM stability checks
- `test_countdown_console.go` - Console message capture
- `test_countdown_antibot.go` - Enhanced stealth attempt

All attempts confirmed: **Bot detection prevents Angular app initialization.**
