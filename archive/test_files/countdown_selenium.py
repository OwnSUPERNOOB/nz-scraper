from selenium import webdriver
from selenium.webdriver.common.by import By
from selenium.webdriver.support.ui import WebDriverWait
from selenium.webdriver.support import expected_conditions as EC
from selenium.webdriver.chrome.options import Options
import time

def scrape_countdown():
    url = "https://www.countdown.co.nz/shop/browse/specials"
    
    # Set up Chrome options
    chrome_options = Options()
    chrome_options.add_argument('--headless')
    chrome_options.add_argument('--no-sandbox')
    chrome_options.add_argument('--disable-dev-shm-usage')
    chrome_options.add_argument('--disable-blink-features=AutomationControlled')
    chrome_options.add_argument('user-agent=Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36')
    
    print(f"Initializing Chrome driver...")
    driver = webdriver.Chrome(options=chrome_options)
    
    try:
        print(f"Navigating to {url}...")
        driver.get(url)
        
        print("Waiting for page to load...")
        # Wait for body to be present
        WebDriverWait(driver, 30).until(
            EC.presence_of_element_located((By.TAG_NAME, "body"))
        )
        
        # Wait for any product-related elements
        print("Waiting for product elements...")
        time.sleep(10)  # Give time for JavaScript to execute
        
        # Get page source
        html_content = driver.page_source
        
        # Save to file
        with open('/tmp/countdown_selenium.html', 'w', encoding='utf-8') as f:
            f.write(html_content)
        
        print(f"Saved {len(html_content)} characters to /tmp/countdown_selenium.html")
        
        # Take a screenshot
        driver.save_screenshot('/tmp/countdown_selenium.png')
        print("Screenshot saved to /tmp/countdown_selenium.png")
        
    finally:
        driver.quit()

if __name__ == "__main__":
    scrape_countdown()
