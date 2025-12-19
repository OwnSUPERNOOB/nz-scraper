import asyncio
from playwright.async_api import async_playwright

async def scrape_countdown():
    url = "https://www.countdown.co.nz/shop/browse/specials"
    
    async with async_playwright() as p:
        # Launch browser with more realistic settings
        browser = await p.chromium.launch(
            headless=True,
            args=[
                '--disable-blink-features=AutomationControlled',
                '--disable-features=IsolateOrigins,site-per-process'
            ]
        )
        
        # Create a new page with a real user agent
        page = await browser.new_page(
            user_agent='Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36',
            viewport={'width': 1920, 'height': 1080}
        )
        
        # Add extra headers to look more like a real browser
        await page.set_extra_http_headers({
            'Accept-Language': 'en-NZ,en-GB;q=0.9,en-US;q=0.8,en;q=0.7',
            'Accept': 'text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8',
            'Accept-Encoding': 'gzip, deflate, br',
            'Connection': 'keep-alive',
        })
        
        print(f"Navigating to {url}...")
        
        # Navigate to the specials page
        await page.goto(url, timeout=60000)
        
        # Wait for page to fully load
        print("Waiting for page to load...")
        await page.wait_for_load_state('networkidle')
        
        # Wait for product tiles to appear (adjust selector based on actual page structure)
        print("Waiting for product elements...")
        try:
            # Try to wait for product elements - common selectors for product listings
            await page.wait_for_selector('cdx-card, [class*="product"], [class*="tile"], article', timeout=30000)
            print("Product elements found!")
        except Exception as e:
            print(f"No product elements found with initial selector: {e}")
            print("Trying alternative selectors...")
            
        # Wait a bit more for all content to load
        await asyncio.sleep(5)
        
        # Get the page content
        content = await page.content()
        
        # Save to file for inspection
        with open('/tmp/countdown_loaded.html', 'w', encoding='utf-8') as f:
            f.write(content)
        
        print(f"Saved {len(content)} characters to /tmp/countdown_loaded.html")
        
        # Take a screenshot to see what the page looks like
        await page.screenshot(path='/tmp/countdown_page.png')
        print("Screenshot saved to /tmp/countdown_page.png")
        
        await browser.close()

if __name__ == "__main__":
    asyncio.run(scrape_countdown())
