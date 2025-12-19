package scrapers

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/chromedp/chromedp"
)

// StealthBrowserOptions returns chromedp options with advanced anti-detection
func StealthBrowserOptions() []chromedp.ExecAllocatorOption {
	// Real Chrome user agent (updated regularly)
	userAgent := "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
	
	return []chromedp.ExecAllocatorOption{
		chromedp.NoFirstRun,
		chromedp.NoDefaultBrowserCheck,
		chromedp.DisableGPU,
		
		// Headless mode settings
		chromedp.Flag("headless", "new"), // Use new headless mode (harder to detect)
		chromedp.Flag("disable-blink-features", "AutomationControlled"),
		
		// Window size (common desktop resolution)
		chromedp.WindowSize(1920, 1080),
		
		// User agent
		chromedp.UserAgent(userAgent),
		
		// Language and locale
		chromedp.Flag("lang", "en-NZ,en-US;q=0.9,en;q=0.8"),
		chromedp.Flag("accept-language", "en-NZ,en-US;q=0.9,en;q=0.8"),
		
		// Disable automation flags
		chromedp.Flag("disable-automation", true),
		chromedp.Flag("disable-blink-features", "AutomationControlled"),
		chromedp.Flag("excludeSwitches", "enable-automation"),
		
		// Additional stealth flags
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-setuid-sandbox", true),
		chromedp.Flag("disable-web-security", false),
		chromedp.Flag("disable-features", "IsolateOrigins,site-per-process"),
		
		// Pretend to be a normal browser
		chromedp.Flag("enable-features", "NetworkService,NetworkServiceInProcess"),
	}
}

// InjectStealthScripts adds JavaScript to make browser appear more human
func InjectStealthScripts(ctx context.Context) error {
	// Scripts to hide automation
	stealthScript := `
		// Override the navigator.webdriver property
		Object.defineProperty(navigator, 'webdriver', {
			get: () => false,
		});

		// Override the navigator.plugins to appear normal
		Object.defineProperty(navigator, 'plugins', {
			get: () => [1, 2, 3, 4, 5],
		});

		// Override the navigator.languages
		Object.defineProperty(navigator, 'languages', {
			get: () => ['en-NZ', 'en-US', 'en'],
		});

		// Chrome runtime
		window.chrome = {
			runtime: {},
		};

		// Permissions
		const originalQuery = window.navigator.permissions.query;
		window.navigator.permissions.query = (parameters) => (
			parameters.name === 'notifications' ?
				Promise.resolve({ state: Notification.permission }) :
				originalQuery(parameters)
		);

		// Add some randomness to make it look more human
		const originalGetTimezoneOffset = Date.prototype.getTimezoneOffset;
		Date.prototype.getTimezoneOffset = function() {
			return originalGetTimezoneOffset.call(this);
		};
	`

	return chromedp.Run(ctx,
		chromedp.Evaluate(stealthScript, nil),
	)
}

// HumanLikeDelay simulates human-like delays between actions
func HumanLikeDelay(minMs, maxMs int) time.Duration {
	delay := rand.Intn(maxMs-minMs) + minMs
	return time.Duration(delay) * time.Millisecond
}

// ScrollPageSlowly simulates human scrolling behavior
func ScrollPageSlowly(ctx context.Context) error {
	// Scroll down in increments to trigger lazy loading
	scrollScript := `
		new Promise((resolve) => {
			let scrolls = 0;
			const maxScrolls = 5;
			const scrollHeight = document.documentElement.scrollHeight;
			const scrollStep = scrollHeight / maxScrolls;
			
			const scrollInterval = setInterval(() => {
				window.scrollBy(0, scrollStep);
				scrolls++;
				
				if (scrolls >= maxScrolls) {
					clearInterval(scrollInterval);
					window.scrollTo(0, 0); // Scroll back to top
					setTimeout(resolve, 500);
				}
			}, 300);
		});
	`

	return chromedp.Run(ctx,
		chromedp.Evaluate(scrollScript, nil),
	)
}

// WaitForCloudflare attempts to wait for Cloudflare challenge to complete
func WaitForCloudflare(ctx context.Context, maxWaitSeconds int) error {
	log.Printf("⏳ Waiting for Cloudflare challenge (max %d seconds)...", maxWaitSeconds)
	
	// Check for Cloudflare challenge indicators
	cloudflareCheckScript := `
		(function() {
			const title = document.title.toLowerCase();
			const body = document.body.innerText.toLowerCase();
			
			// Check for Cloudflare challenge indicators
			if (title.includes('just a moment') || 
				body.includes('checking your browser') ||
				body.includes('cloudflare')) {
				return true; // Still on Cloudflare page
			}
			return false; // Challenge passed
		})()
	`

	startTime := time.Now()
	checkInterval := 2 * time.Second
	
	for {
		// Check if we've exceeded max wait time
		if time.Since(startTime) > time.Duration(maxWaitSeconds)*time.Second {
			return fmt.Errorf("cloudflare challenge timeout after %d seconds", maxWaitSeconds)
		}

		var stillOnCloudflare bool
		err := chromedp.Run(ctx,
			chromedp.Evaluate(cloudflareCheckScript, &stillOnCloudflare),
		)

		if err != nil {
			log.Printf("⚠️  Error checking Cloudflare status: %v", err)
			// Continue anyway
			break
		}

		if !stillOnCloudflare {
			log.Printf("✅ Cloudflare challenge appears to have passed")
			return nil
		}

		log.Printf("⏳ Still on Cloudflare challenge page, waiting... (%.0fs elapsed)", time.Since(startTime).Seconds())
		time.Sleep(checkInterval)
	}

	return nil
}

// FetchWithAdvancedStealth uses advanced anti-detection techniques
func FetchWithAdvancedStealth(url string, waitForSelector string, maxWaitSeconds int) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(maxWaitSeconds+30)*time.Second)
	defer cancel()

	// Create Chrome instance with stealth options
	opts := StealthBrowserOptions()
	allocCtx, cancelAlloc := chromedp.NewExecAllocator(ctx, opts...)
	defer cancelAlloc()

	taskCtx, cancelTask := chromedp.NewContext(allocCtx, chromedp.WithLogf(log.Printf))
	defer cancelTask()

	var htmlContent string

	// Navigate with stealth
	err := chromedp.Run(taskCtx,
		chromedp.Navigate(url),
		chromedp.ActionFunc(func(ctx context.Context) error {
			// Inject stealth scripts immediately
			return InjectStealthScripts(ctx)
		}),
		chromedp.Sleep(HumanLikeDelay(2000, 4000)), // Random initial delay
	)

	if err != nil {
		return "", fmt.Errorf("navigation failed: %w", err)
	}

	// Wait for Cloudflare
	if err := WaitForCloudflare(taskCtx, maxWaitSeconds); err != nil {
		log.Printf("⚠️  Cloudflare wait failed: %v", err)
		// Continue anyway to get whatever content is available
	}

	// Simulate human scrolling
	if err := ScrollPageSlowly(taskCtx); err != nil {
		log.Printf("⚠️  Scrolling failed: %v", err)
	}

	// Additional wait for dynamic content
	time.Sleep(HumanLikeDelay(2000, 3000))

	// Try to wait for specific element if provided
	if waitForSelector != "" {
		err = chromedp.Run(taskCtx,
			chromedp.WaitVisible(waitForSelector, chromedp.ByQuery),
		)
		if err != nil {
			log.Printf("⚠️  Element wait failed for '%s': %v", waitForSelector, err)
			// Continue to get HTML anyway
		}
	}

	// Get the final HTML
	err = chromedp.Run(taskCtx,
		chromedp.OuterHTML("html", &htmlContent),
	)

	if err != nil {
		return "", fmt.Errorf("failed to get HTML: %w", err)
	}

	return htmlContent, nil
}
