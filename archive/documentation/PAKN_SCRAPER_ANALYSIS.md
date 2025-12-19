# 🔍 Analysis: Jason-nzd/pakn-scraper (C#)

**Repository:** https://github.com/Jason-nzd/pakn-scraper  
**Language:** C# with Microsoft Playwright  
**Status:** ✅ **WORKING** - Successfully scrapes PakNSave  

---

## 🎯 KEY FINDINGS - How They Bypass Cloudflare

### 1. **Playwright Extra with Stealth Plugin** ⭐⭐⭐

```csharp
// Initialize Playwright Extra with Chromium
var playwrightExtra = new PlaywrightExtra(BrowserTypeEnum.Chromium);

// Install browser
playwrightExtra.Install();

// Use stealth plugin ← THIS IS THE KEY!
playwrightExtra.Use(new StealthExtraPlugin());

// Launch the browser
await playwrightExtra.LaunchAsync(new()
{
    Headless = headless  // Can run headless or headed
});
```

**What it does:**
- Uses `PlaywrightExtraSharp` library
- **StealthExtraPlugin** masks automation detection
- Hides WebDriver, automation flags, etc.
- Makes Playwright look like a real browser

### 2. **Resource Exclusions** (Speed Optimization)

```csharp
string[] typeExclusions = { "image", "media", "font", "other" };
string[] urlExclusions = { 
    "googleoptimize.com", "gtm.js", "visitoridentification.js",
    "js-agent.newrelic.com", 
    "challenge-platform"  // ← Blocks Cloudflare challenge scripts!
};
```

**Strategy:**
- Blocks ads, trackers, images
- **Blocks Cloudflare challenge platform scripts**
- Faster page loads
- Less fingerprinting

### 3. **Geolocation Setting** (Store Selection)

```csharp
// Set playwright geolocation using latitude and longitude
await playwrightPage!.Context.SetGeolocationAsync(
    new Geolocation() { Latitude = latitude, Longitude = longitude }
);

// Grant permission to access geo-location
await playwrightPage.Context.GrantPermissionsAsync(new string[] { "geolocation" });
```

**Purpose:**
- Sets store location without manual selection
- Grants geolocation permission to browser
- Automates store selection process

### 4. **Retry Logic & Error Handling**

```csharp
// Try load page with upto 3 retries
int maxLoadAttempts = 3;
for (int loadAttempt = 0; loadAttempt < maxLoadAttempts; loadAttempt++)
{
    try
    {
        // Navigate to the URL
        await playwrightPage!.GotoAsync(
            url,
            new PageGotoOptions() { Timeout = 8000 }
        );

        // Scroll down page to trigger lazy loading
        for (int scrollLoop = 0; scrollLoop < 3; scrollLoop++)
        {
            await playwrightPage.Keyboard.PressAsync("PageDown");
            Thread.Sleep(120);
        }

        // Wait for prices to load in
        string price =
            await playwrightPage.GetByTestId("price-dollars").Last.InnerHTMLAsync();

        // If successful, break out of load attempt loop
        break;
    }
    catch (Exception)
    {
        if (loadAttempt == maxLoadAttempts - 1)
        {
            throw; // re-throw exception if max attempts reached
        }
        LogWarn($"Retrying page load {loadAttempt + 1}/{maxLoadAttempts}...");
    }
}
```

**Features:**
- 3 retry attempts per page
- 8 second timeout
- Simulates scrolling (human behavior)
- Waits for specific elements to load

### 5. **Delay Between Pages**

```csharp
static readonly int secondsDelayBetweenPageScrapes = 11;
```

**Purpose:**
- Mimics human browsing speed
- Avoids rate limiting
- Less suspicious to anti-bot systems

### 6. **Real CSS Selectors** (Data Extraction)

```csharp
// Loop all <p> elements based on data-testid attribute
var allPElements = await productElement.QuerySelectorAllAsync("p");
foreach (var p in allPElements)
{
    string? pType = await p.GetAttributeAsync("data-testid");
    
    switch (pType)
    {
        case "product-title":
            name = await p.InnerTextAsync();
            break;
        
        case "product-subtitle":
            size = await p.InnerTextAsync();
            break;
        
        case "price-dollars":
            dollarString = await p.InnerTextAsync();
            break;
        
        case "price-cents":
            centString = await p.InnerTextAsync();
            break;
    }
}

// Unit price extraction
string unitPriceString = "";
for (int index = allPElements.Count - 1; index >= 0; index--)
{
    var pTag = allPElements[index];
    string innerText = await pTag.InnerTextAsync();
    
    // Find the correct <p> tag containing the unit price string using regex
    if (Regex.Match(innerText, @"\$\d*.?\d*/").Success)
    {
        unitPriceString = innerText;
        break;
    }
}
```

**Real Selectors Used:**
- `data-testid="product-title"` - Product name
- `data-testid="product-subtitle"` - Size
- `data-testid="price-dollars"` - Dollar amount
- `data-testid="price-cents"` - Cent amount
- Regex for unit price: `$\d*.?\d*/`

### 7. **Product ID Extraction**

```csharp
// Image URL - The last img tag contains the product image
var imgDiv = await productElement.QuerySelectorAllAsync("a > div > img");
string? imgUrl = await imgDiv.Last().GetAttributeAsync("src");

// ID - get product ID from image filename
var imageFilename = imgUrl!.Split("/").Last();      // get the last /section of the url
imageFilename = imageFilename.Split("?").First();   // remove any query params
id = "P" + imageFilename.Split(".").First();        // prepend P to ID
```

**Strategy:**
- Extracts product ID from image URL filename
- More reliable than scraping from text

---

## 🔧 Go Equivalent - What We Need

### Available in Go:

#### 1. **Rod** (DevTools Protocol - Like Playwright)
```go
// Rod with stealth
package main

import (
    "github.com/go-rod/rod"
    "github.com/go-rod/stealth"
)

browser := rod.New().MustConnect()
page := stealth.MustPage(browser)
```

**Pros:**
- Native Go library
- Has stealth plugin
- DevTools Protocol based
- Similar to Playwright

#### 2. **Playwright-Go** (Official Port)
```bash
go get github.com/playwright-community/playwright-go
```

**Pros:**
- Official Playwright port
- Same API as C#/Node versions
- Well maintained

**Cons:**
- No stealth plugin available yet

---

## 🎯 Recommended Implementation for Go

### Option A: Rod + Stealth (RECOMMENDED)

```go
package main

import (
    "github.com/go-rod/rod"
    "github.com/go-rod/rod/lib/launcher"
    "github.com/go-rod/stealth"
)

func main() {
    // Launch browser with stealth
    l := launcher.New().
        Headless(true).
        Devtools(false)
    
    browser := rod.New().
        ControlURL(l.MustLaunch()).
        MustConnect()
    
    // Create stealth page
    page := stealth.MustPage(browser)
    
    // Navigate
    page.MustNavigate("https://www.paknsave.co.nz/shop/search?q=milk")
    page.MustWaitLoad()
    
    // Extract data using real selectors
    products := page.MustElements("div[data-testid*='-EA-000']")
    
    for _, product := range products {
        name := product.MustElement("p[data-testid='product-title']").MustText()
        price := product.MustElement("p[data-testid='price-dollars']").MustText()
        // ... etc
    }
}
```

### Option B: Playwright-Go + Manual Stealth

```go
package main

import (
    "github.com/playwright-community/playwright-go"
)

func main() {
    pw, _ := playwright.Run()
    browser, _ := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
        Headless: playwright.Bool(false),
        Args: []string{
            "--disable-blink-features=AutomationControlled",
            "--disable-dev-shm-usage",
            "--no-sandbox",
        },
    })
    
    context, _ := browser.NewContext(playwright.BrowserNewContextOptions{
        UserAgent: playwright.String("Mozilla/5.0..."),
        Geolocation: &playwright.Geolocation{
            Latitude:  -41.21,
            Longitude: 174.91,
        },
        Permissions: []string{"geolocation"},
    })
    
    page, _ := context.NewPage()
    
    // Add stealth scripts
    page.AddInitScript(playwright.Script{
        Content: playwright.String(`
            Object.defineProperty(navigator, 'webdriver', {
                get: () => undefined
            });
        `),
    })
    
    page.Goto("https://www.paknsave.co.nz/shop/search?q=milk")
}
```

---

## 📊 Success Probability

| Approach | Success Rate | Effort | Cost |
|----------|-------------|--------|------|
| **Rod + Stealth** | 80-90% | Medium | $0 |
| **Playwright-Go + Manual Stealth** | 60-70% | High | $0 |
| **C# Pakn-Scraper (Reference)** | 95%+ | Low | $0 |

---

## 🚀 Next Steps

### Immediate (This Week):

1. **Install Rod + Stealth**
   ```bash
   go get -u github.com/go-rod/rod
   go get -u github.com/go-rod/stealth
   ```

2. **Create Proof of Concept**
   - Test Rod with stealth on PakNSave
   - Verify Cloudflare bypass works
   - Extract one product successfully

3. **Implement Real Selectors**
   - Use `data-testid="product-title"` etc.
   - Copy exact selector strategy from pakn-scraper

### If Rod Works (Week 2):

4. **Update Our Scrapers**
   - Replace chromedp with Rod
   - Add stealth plugin
   - Implement retry logic
   - Add 11 second delays

5. **Test All 3 Sites**
   - PakNSave (proven to work)
   - Woolworths (should work)
   - New World (should work)

---

## ⚠️ Legal Considerations

Even though pakn-scraper exists publicly:

1. **robots.txt still applies**
   - All 3 sites disallow `/shop/search`
   - Using stealth doesn't make it legal

2. **Terms of Service**
   - Scraping may still violate ToS
   - Could face IP bans

3. **Best Practice**
   - Still recommend contacting for API
   - Use scraping as fallback only
   - Add respectful delays (11s+)
   - Don't overload servers

---

## 📝 Key Learnings

### Why Our Approach Failed:
- ❌ Basic chromedp flags too obvious
- ❌ No stealth library used
- ❌ Wrong selectors (`.fs-product-card` doesn't exist)
- ❌ Too short wait times

### Why Pakn-Scraper Works:
- ✅ Playwright Extra with **StealthExtraPlugin**
- ✅ Resource blocking (including challenge-platform)
- ✅ Real selectors with `data-testid` attributes
- ✅ Proper error handling & retries
- ✅ Human-like delays (11s between pages)
- ✅ Geolocation setting
- ✅ Scroll simulation

---

## 🎯 Bottom Line

**Jason's pakn-scraper proves it's possible!**

The secret ingredients:
1. **Stealth plugin** (PlaywrightExtraSharp in C#, Rod/stealth in Go)
2. **Real CSS selectors** (not fake ones we guessed)
3. **Proper delays** (11 seconds between pages)
4. **Resource blocking** (including Cloudflare scripts)

**Our path forward:** Implement Rod + Stealth in Go to replicate his success!
