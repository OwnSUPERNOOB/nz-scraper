# API Research - NZ Supermarket Stores

## Summary
All three stores (PakNSave, Woolworths, New World) appear to use internal APIs (likely `/v1`, `/v4` endpoints) but these are **not publicly documented** and would require reverse engineering.

## Findings

### robots.txt Analysis

**PakNSave** (`https://www.paknsave.co.nz/robots.txt`):
- Disallows: `/shop/search` (confirms search scraping is not allowed)
- Has sitemaps available
- No public API documentation mentioned

**Woolworths** (`https://www.woolworths.co.nz/robots.txt`):
- Disallows: `/shop/search` (search scraping not allowed)
- Disallows: `/shop/my-account/` (protected user areas)
- No public API documentation

**New World** (`https://www.newworld.co.nz/robots.txt`):
- Disallows: `/shop/search` (search scraping not allowed)
- Similar restrictions to PakNSave
- No public API documentation

### Potential API Endpoints

All three sites reference `/v1` and `/v4` API versions in their HTML source, suggesting they use internal REST APIs. However:

1. **Not Publicly Documented**: No developer portals or API docs found
2. **Protected by Cloudflare**: API endpoints likely have same Cloudflare protection
3. **Authentication Required**: Internal APIs likely require tokens/sessions
4. **Terms of Service**: Using undocumented APIs violates ToS

## Official API Access

### How to Request Official Access

1. **Foodstuffs North Island** (PakNSave, New World)
   - Website: https://www.foodstuffs.co.nz/
   - Contact: Look for "Developer" or "API" sections
   - Email: General inquiries through contact form

2. **Woolworths New Zealand**
   - Website: https://www.woolworths.co.nz/
   - Parent: Woolworths Group (Australia)
   - Contact: Corporate partnerships or developer relations

### What to Request

When contacting for API access:
- **Purpose**: Product price comparison service
- **Use Case**: Helping consumers find best prices
- **Volume**: Expected API call frequency
- **Data Needed**: Product search, pricing, store locations
- **Commercial Use**: Clarify if commercial or personal project

## Recommendations

### Option A: Official Partnership (Recommended)
✅ Legal and compliant
✅ Reliable data
✅ Support from providers
❌ May take time to establish
❌ May require fees or revenue sharing

### Option B: Reverse Engineer Internal APIs (Not Recommended)
⚠️ Violates Terms of Service
⚠️ APIs can change without notice
⚠️ Still protected by Cloudflare
⚠️ Legal risks
❌ Not sustainable long-term

### Option C: Alternative Data Sources
Consider using:
- Price comparison services that already have partnerships
- Public datasets (if available)
- Manual data entry with user crowdsourcing
- Focus on one store with less strict protection

## Next Steps

1. **Contact stores officially** for API access
2. **While waiting**, implement Option 2 (advanced anti-detection)
3. **Prepare fallback**: Manual entry or user-submitted prices
4. **Consider pivot**: Partner with existing price comparison sites

## Legal Considerations

⚠️ **Important**: Web scraping may violate:
- Terms of Service
- Computer Fraud and Abuse regulations
- Copyright/database rights
- Privacy laws

Always seek legal advice before scraping commercial websites.

---
*Last Updated: 31 October 2025*
