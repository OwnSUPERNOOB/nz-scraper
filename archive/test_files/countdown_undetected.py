#!/usr/bin/env python3
"""
Countdown NZ scraper using undetected-chromedriver to bypass Cloudflare
"""

import undetected_chromedriver as uc
from selenium.webdriver.common.by import By
from selenium.webdriver.support.ui import WebDriverWait
from selenium.webdriver.support import expected_conditions as EC
import time
import json

def scrape_countdown(search_query="milk"):
    """
    Scrape Countdown specials or search results using undetected-chromedriver
    """
    print(f"🔍 Initializing undetected Chrome driver...")
    
    # Options for Chrome
    options = uc.ChromeOptions()
    # Use headless mode - undetected-chromedriver makes this less detectable
    # options.add_argument('--headless=new')  # Comment out to see the browser
    options.add_argument('--no-sandbox')
    options.add_argument('--disable-dev-shm-usage')
    
    # Initialize undetected Chrome
    driver = uc.Chrome(options=options, use_subprocess=True)
    
    try:
        # Navigate to Countdown specials page
        url = f"https://www.countdown.co.nz/shop/search?search={search_query}"
        print(f"📍 Navigating to: {url}")
        driver.get(url)
        
        # Give extra time for Cloudflare challenge
        print("⏳ Waiting for Cloudflare challenge...")
        time.sleep(5)
        
        # Check if we hit Cloudflare
        page_source = driver.page_source
        if "Just a moment" in page_source or "cloudflare" in page_source.lower()[:1000]:
            print("⚠️  Detected Cloudflare challenge page, waiting longer...")
            time.sleep(10)
        
        # Scroll to trigger lazy loading
        print("📜 Scrolling to load products...")
        for _ in range(3):
            driver.execute_script("window.scrollBy(0, window.innerHeight);")
            time.sleep(1)
        
        # Scroll back to top
        driver.execute_script("window.scrollTo(0, 0);")
        time.sleep(2)
        
        # Wait for product elements to appear
        print("⏳ Waiting for products to load...")
        try:
            # Try multiple selectors
            selectors = [
                (By.CSS_SELECTOR, "[data-testid='product-card']"),
                (By.CSS_SELECTOR, "article[class*='product']"),
                (By.CSS_SELECTOR, ".product-stamp"),
                (By.CSS_SELECTOR, "[class*='ProductCard']"),
            ]
            
            products_found = False
            for by, selector in selectors:
                try:
                    WebDriverWait(driver, 10).until(
                        EC.presence_of_element_located((by, selector))
                    )
                    products = driver.find_elements(by, selector)
                    if products:
                        print(f"✅ Found {len(products)} products using selector: {selector}")
                        products_found = True
                        break
                except:
                    continue
            
            if not products_found:
                print("⚠️  No products found with any selector")
                # Save HTML for debugging
                with open('/tmp/countdown_undetected.html', 'w', encoding='utf-8') as f:
                    f.write(driver.page_source)
                print(f"📄 Page size: {len(driver.page_source)} bytes")
                print(f"💾 Saved HTML to /tmp/countdown_undetected.html for inspection")
                print(f"🔍 Page title: {driver.title}")
                
                # Check for Cloudflare
                if "cloudflare" in driver.page_source.lower():
                    print("❌ Still stuck on Cloudflare challenge")
                    return
        except Exception as e:
            print(f"❌ Error waiting for products: {e}")
            with open('/tmp/countdown_undetected.html', 'w', encoding='utf-8') as f:
                f.write(driver.page_source)
            print(f"💾 Saved HTML to /tmp/countdown_undetected.html")
            return
        
        # Parse product data
        print("\n📦 Extracting product data...")
        results = []
        
        for idx, product in enumerate(products[:10], 1):  # Limit to first 10
            try:
                # Extract product name
                name_elem = None
                for selector in ["h3", "[data-testid='product-title']", ".product-title"]:
                    try:
                        name_elem = product.find_element(By.CSS_SELECTOR, selector)
                        break
                    except:
                        continue
                
                name = name_elem.text.strip() if name_elem else "N/A"
                
                # Extract price
                price = "N/A"
                try:
                    dollars = product.find_element(By.CSS_SELECTOR, "[data-testid='price-dollars'], .price-dollars").text
                    cents = product.find_element(By.CSS_SELECTOR, "[data-testid='price-cents'], .price-cents").text
                    price = f"${dollars}.{cents}"
                except:
                    try:
                        price_elem = product.find_element(By.CSS_SELECTOR, "[class*='price']")
                        price = price_elem.text.strip()
                    except:
                        pass
                
                if name != "N/A":
                    print(f"  {idx}. {name} - {price}")
                    results.append({"name": name, "price": price})
                    
            except Exception as e:
                print(f"  ⚠️  Error parsing product {idx}: {e}")
                continue
        
        print(f"\n✅ Successfully scraped {len(results)} products")
        
        # Save results to JSON
        with open('/tmp/countdown_products.json', 'w', encoding='utf-8') as f:
            json.dump(results, f, indent=2, ensure_ascii=False)
        print("💾 Saved results to /tmp/countdown_products.json")
        
        return results
        
    finally:
        print("🛑 Closing browser...")
        driver.quit()

if __name__ == "__main__":
    scrape_countdown("milk")
