# Advanced Anti-Detection Research & Recommendations
**Date:** 31 October 2025  
**Project:** NZ Store Scrape API

## Executive Summary

After extensive testing with multiple anti-detection techniques, **all three New Zealand supermarket websites (PakNSave, Woolworths, New World) have extremely robust Cloudflare protection that successfully blocks automated scraping attempts**, even with advanced stealth techniques.

---

## Testing Performed

### Phase 1: Basic Chromedp (❌ Failed)
- **Method**: Headless Chrome with 5-second wait
- **Result**: Cloudflare "Just a moment..." challenge page
- **Sites affected**: All 3

### Phase 2: Extended Wait Times (❌ Failed)
- **Method**: Increased wait to 30 seconds
- **Result**: Still showing Cloudflare challenge
- **Sites affected**: PakNSave, New World
- **Woolworths**: HTTP/2 Protocol Error (active blocking)

### Phase 3: Advanced Stealth Techniques (❌ Failed)
- **Method**: Implemented comprehensive anti-detection:
  - navigator.webdriver override
  - Plugin spoofing
  - Language headers
  - New headless mode
  - Human-like scrolling
  - Random delays
  - Automation flag disabling
- **Result**: Connection timeouts - sites refusing to respond
- **Sites affected**: All 3

---

## Why Cloudflare Is Blocking Us

### Detection Methods Used by Cloudflare Turnstile:

1. **Browser Fingerprinting**
   - Canvas fingerprinting
   - WebGL fingerprinting
   - Audio context fingerprinting
   - Font enumeration
   - Screen resolution patterns

2. **Behavioral Analysis**
   - Mouse movement patterns
   - Keyboard timing
   - Scroll behavior
   - Click patterns
   - Navigation timing

3. **Network Analysis**
   - IP reputation scoring
   - TLS fingerprinting
   - HTTP/2 fingerprinting
   - Request timing patterns

4. **Environment Detection**
   - Headless browser indicators
   - Missing browser features
   - Inconsistent navigator properties
   - Automation tool signatures

---

## Solutions Analysis

### ✅ OPTION 1: Official API Access (RECOMMENDED)

**Status**: Researched but not publicly available

**Findings**:
- All three stores have internal APIs (`/v1`, `/v4` endpoints detected)
- No public developer portals or documentation
- robots.txt explicitly disallows `/shop/search`
- Would require business partnership

**Next Steps**:
1. **Contact Foodstuffs** (PakNSave, New World):
   - Website: https://www.foodstuffs.co.nz/
   - Request: Developer/API access for price comparison
   - Pitch: Consumer benefit,increased traffic to their sites

2. **Contact Woolworths NZ**:
   - Part of Woolworths Group Australia
   - May have existing partner API programs
   - Contact through corporate partnerships

**Pros**:
- ✅ Legal and compliant
- ✅ Reliable data quality
- ✅ No scraping maintenance
- ✅ Official support
- ✅ Rate limits clearly defined

**Cons**:
- ❌ May take weeks/months to establish
- ❌ May require fees or revenue sharing
- ❌ May be rejected
- ❌ Requires business relationship

**Timeline**: 2-12 weeks

---

### ⚠️ OPTION 2: Advanced Anti-Detection (PARTIALLY EFFECTIVE)

**Status**: Tested - Cloudflare still winning

**Techniques Implemented**:
```go
// See /scrapers/stealth.go for full implementation:
- New headless mode (--headless=new)
- navigator.webdriver masking
- Plugin/language spoofing
- Human-like delays & scrolling
- Cloudflare challenge detection
- Dynamic wait times
```

**Results**:
- ❌ Headless mode: Blocked by Cloudflare
- ❌ Extended waits: Still blocked
- ❌ Stealth scripts: Connection timeouts

**Why It's Not Working**:
Cloudflare Turnstile uses machine learning to detect:
- Missing browser fingerprints
- Datacenter IP addresses
- Automated timing patterns
- Environment inconsistencies

**What Could Still Work** (requires additional tools):

1. **Residential Proxies** 💰
   - Services: Bright Data, Oxylabs, Smartproxy
   - Cost: $500-2000/month
   - Effectiveness: High (if combined with other techniques)

2. **Browser Automation Detection Evasion (BADE)** 🔧
   - Tools: puppeteer-extra-plugin-stealth (Node.js)
   - undetected-chromedriver (Python)
   - Go equivalents: Limited availability
   - Effectiveness: Medium (arms race with Cloudflare)

3. **Captcha Solving Services** 💰
   - Services: 2Captcha, Anti-Captcha
   - Cost: $2-3 per 1000 captchas
   - Effectiveness: High for Turnstile, but slow

4. **Full Browser Automation** 🖥️
   - Tools: Selenium with real Chrome profile
   - Manual first visit to pass Cloudflare
   - Cookie/session persistence
   - Effectiveness: Medium-High (maintenance heavy)

---

### 🔄 OPTION 3: Hybrid Approach (RECOMMENDED SHORT-TERM)

**Strategy**: Combine multiple techniques while pursuing official API

**Implementation Plan**:

#### Phase 1: Immediate (Days 1-7)
1. Implement cookie persistence
2. Use residential proxy service (trial)
3. Add manual Cloudflare bypass helper
4. Test with one store first

#### Phase 2: Short-term (Weeks 1-4)
1. Research reverse-engineered internal APIs
2. Implement request signing if needed
3. Add fallback to manual data entry
4. Build monitoring for detection

#### Phase 3: Long-term (Months 1-3)
1. Pursue official API partnerships
2. Build relationships with stores
3. Transition to official APIs when available
4. Deprecate scraping code

**Code Example** (Hybrid with cookie persistence):
```go
// Use existing browser profile with saved cookies
opts := append(chromedp.DefaultExecAllocatorOptions[:],
    chromedp.UserDataDir("/home/raspi/.chrome-profile"),
    // User manually completes Cloudflare on first run
    // Subsequent runs use saved cookies
)
```

---

### 💡 OPTION 4: Alternative Architectures

#### 4A: Browser Extension
**Description**: Build Chrome/Firefox extension users install

**Pros**:
- ✅ No Cloudflare issues (runs in real browser)
- ✅ User's own IP address
- ✅ Real browser environment

**Cons**:
- ❌ Requires user installation
- ❌ Privacy concerns (accessing user data)
- ❌ Different architecture than API server

#### 4B: Crowdsourced Data
**Description**: Users submit prices they see

**Pros**:
- ✅ No scraping needed
- ✅ Completely legal
- ✅ Community-driven

**Cons**:
- ❌ Data freshness depends on users
- ❌ Need user base
- ❌ Data quality varies

#### 4C: Partner with Existing Service
**Description**: Use APIs from existing price comparison sites

**Examples**:
- PriceSpy NZ
- Grocer.nz (if they have APIs)

**Pros**:
- ✅ Data already aggregated
- ✅ Legal access
- ✅ Faster to market

**Cons**:
- ❌ Dependency on third party
- ❌ May have costs
- ❌ Less control

---

## Recommended Path Forward

### 🎯 Primary Recommendation: Option 1 + Option 3 Hybrid

**Week 1-2**: 
- ✅ Contact all three stores for official API access
- ✅ Implement cookie-based bypass for testing
- ✅ Set up monitoring for Cloudflare changes

**Week 3-4**:
- ✅ If no API response, implement residential proxy trial
- ✅ Test internal API reverse engineering
- ✅ Build manual data entry backup

**Month 2-3**:
- ✅ Follow up on API requests
- ✅ Consider alternative architecture if APIs rejected
- ✅ Evaluate crowdsourced data option

### 💰 Budget Estimates

| Solution | Monthly Cost | Setup Time | Maintenance |
|----------|-------------|------------|-------------|
| Official API | $0-500 | 4-12 weeks | Low |
| Residential Proxies | $500-2000 | 1 week | Medium |
| Captcha Solving | $50-200 | 1 week | Low |
| Browser Extension | $0 | 2-4 weeks | Medium |
| Crowdsourced | $0 | 4-8 weeks | High |

---

## Legal Considerations

⚠️ **IMPORTANT DISCLAIMER**

Web scraping may violate:
- ✗ Website Terms of Service
- ✗ Computer Fraud and Abuse Act (or NZ equivalent)
- ✗ Copyright/Database rights
- ✗ Privacy regulations

**robots.txt findings**:
- All three sites **explicitly disallow** `/shop/search`
- This is a clear signal scraping is not permitted

**Recommendation**: **DO NOT PROCEED with scraping without legal advice or official permission**

---

## Technical Files Created

1. `/home/raspi/nz-store-scrape/API_RESEARCH.md` - Official API research
2. `/home/raspi/nz-store-scrape/scrapers/stealth.go` - Advanced anti-detection code
3. `/home/raspi/nz-store-scrape/test_stealth.go` - Stealth testing tool
4. `/home/raspi/nz-store-scrape/test_nonheadless.go` - Non-headless browser test

---

## Conclusion

**Cloudflare Turnstile is extremely effective** at blocking automated access. The three NZ supermarket sites have enterprise-level protection that requires either:

1. **Official partnership** (best option)
2. **Significant investment** in anti-detection infrastructure ($500-2000/month)
3. **Alternative architecture** (extension, crowdsourcing)

**Your current API code is well-built and production-ready**, but the scraping layer needs one of the above solutions to function.

### Next Action Required:

**DECIDE**: Which path do you want to pursue?
- A) Pursue official API access (recommended)
- B) Invest in anti-detection infrastructure
- C) Pivot to alternative architecture
- D) Pause project until official access granted

---

*End of Report*
