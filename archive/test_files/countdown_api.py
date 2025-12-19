import requests
import json

def scrape_countdown_api():
    """
    Try to find and call Countdown's API directly instead of scraping HTML
    """
    
    # Headers to make it look like a real browser
    headers = {
        'User-Agent': 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36',
        'Accept': 'application/json, text/plain, */*',
        'Accept-Language': 'en-NZ,en-GB;q=0.9,en-US;q=0.8,en;q=0.7',
        'Referer': 'https://www.countdown.co.nz/shop/browse/specials',
        'Origin': 'https://www.countdown.co.nz'
    }
    
    # Common API endpoint patterns for e-commerce sites
    api_urls = [
        'https://www.countdown.co.nz/api/v1/products/specials',
        'https://www.countdown.co.nz/api/products/specials',
        'https://api.countdown.co.nz/products/specials',
        'https://www.countdown.co.nz/api/v1/products?tags=special',
    ]
    
    for api_url in api_urls:
        print(f"\nTrying API endpoint: {api_url}")
        try:
            response = requests.get(api_url, headers=headers, timeout=10)
            print(f"Status code: {response.status_code}")
            
            if response.status_code == 200:
                print("SUCCESS! Found API endpoint")
                print(f"Response length: {len(response.text)} characters")
                
                # Try to parse as JSON
                try:
                    data = response.json()
                    print(f"JSON data preview: {json.dumps(data, indent=2)[:500]}...")
                    
                    # Save to file
                    with open('/tmp/countdown_api_response.json', 'w') as f:
                        json.dump(data, f, indent=2)
                    print("Saved to /tmp/countdown_api_response.json")
                    return
                except:
                    print("Response is not JSON, saving as text")
                    with open('/tmp/countdown_api_response.txt', 'w') as f:
                        f.write(response.text)
                    print(f"First 500 chars: {response.text[:500]}")
            else:
                print(f"Unexpected status code: {response.status_code}")
                
        except Exception as e:
            print(f"Error: {e}")
    
    print("\nNo API endpoint found. The site likely uses a different structure.")
    print("Let's try to inspect the network requests when loading the page...")

if __name__ == "__main__":
    scrape_countdown_api()
