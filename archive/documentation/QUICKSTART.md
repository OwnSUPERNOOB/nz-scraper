# Quick Start Guide

## 🚀 Get Started in 3 Steps

### Step 1: Start the Server
```bash
cd /home/raspi/nz-store-scrape
export PATH=/usr/local/go/bin:$PATH
./nz-store-scrape
```

You should see:
```
🚀 Starting NZ Store Scrape API server on http://localhost:8081
📍 Endpoints:
   GET  /health - Health check
   POST /search - Search products
```

### Step 2: Test the Health Endpoint
Open a new terminal and run:
```bash
curl http://localhost:8081/health
```

Expected response:
```json
{"service":"nz-store-scrape","status":"ok"}
```

### Step 3: Search for Products
```bash
curl -X POST http://localhost:8081/search \
  -H "Content-Type: application/json" \
  -d '{"location": "Auckland", "item_name": "milk"}'
```

⏳ **First request takes 15-30 seconds** (browser automation + Cloudflare bypass)

💡 **Subsequent requests are instant** (cached for 5 minutes)

## 📋 What You'll Get

For "Auckland" + "milk", the API returns:

✅ **12 stores total** (4 per company)
- 4 closest PakNSave stores
- 4 closest Woolworths stores  
- 4 closest New World stores

✅ **For each store:**
- Store name
- Address
- Distance from location
- Products found

✅ **For each product:**
- Name
- Price
- Size
- Unit price
- Availability
- Product image URL
- Product page URL

## 🎯 Example Request

```bash
curl -X POST http://localhost:8081/search \
  -H "Content-Type: application/json" \
  -d '{
    "location": "Auckland",
    "item_name": "bread"
  }'
```

## 💡 Tips

1. **First Request is Slow**: 15-30 seconds due to Cloudflare bypass
2. **Cached Requests are Fast**: <100ms for same location+item within 5 minutes
3. **Try Different Locations**: Wellington, Christchurch, Queenstown, etc.
4. **Try Different Items**: milk, bread, eggs, butter, cheese, etc.

## 🔧 Troubleshooting

### Port Already in Use
```bash
# Check what's using port 8081
sudo lsof -i :8081

# Kill the process or change port in main.go
```

### Server Won't Start
```bash
# Make sure you're in the right directory
cd /home/raspi/nz-store-scrape

# Make sure Go is in PATH
export PATH=/usr/local/go/bin:$PATH

# Rebuild if needed
go build -o nz-store-scrape
```

### No Products Returned
- CSS selectors may need updating (websites change their HTML)
- Check `scrapers/scrapers.go` and update selectors
- Run with debug logs to see what's happening

## 📚 Learn More

- **README.md** - Full documentation
- **PROJECT_SUMMARY.md** - Complete project overview
- **example_response.json** - See sample API response
- **test_api.sh** - Automated testing script

## 🎉 You're Ready!

Your NZ Store Scrape API is now running. Start comparing prices across Auckland's supermarkets!
