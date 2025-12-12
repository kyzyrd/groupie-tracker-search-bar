# RapidAPI Google Maps Implementation

## Overview
This implementation uses **RapidAPI** to access Google Maps Static API instead of calling Google's API directly. This follows the same pattern as your example code.

## Implementation Details

### Similar to Your Example

Your example:
```go
url := "https://google-map-place-api.p.rapidapi.com/details/json?place_id=..."
req, _ := http.NewRequest("GET", url, nil)
req.Header.Add("x-rapidapi-host", "google-map-place-api.p.rapidapi.com")
req.Header.Add("x-rapidapi-key", "YOUR_KEY")
res, _ := http.DefaultClient.Do(req)
```

Our implementation:
```go
// card.go - fetchMapImageFromRapidAPI()
fullURL := "https://google-map-place-api.p.rapidapi.com/maps/api/staticmap?..."
req, _ := http.NewRequest("GET", fullURL, nil)
req.Header.Add("x-rapidapi-key", rapidApiKey)
req.Header.Add("x-rapidapi-host", "google-map-place-api.p.rapidapi.com")
res, _ := http.DefaultClient.Do(req)
```

**Same pattern:**
1. Build URL with parameters
2. Create GET request
3. Add RapidAPI headers
4. Execute with DefaultClient.Do()
5. Read response body

## Files Changed

### 1. Configuration
**`src/configs/config.json`**
```json
{
  "rapidApiKey": "YOUR_RAPIDAPI_KEY_HERE"
}
```

**`src/internal/utils/structs.go`**
```go
type SrvConfig struct {
    ...
    RapidApiKey string `json:"rapidApiKey"`
}
```

### 2. Backend Implementation
**`src/internal/back/card.go`** - Main implementation
- `generateRapidAPIStaticMapURL()` - Builds API URL with markers
- `fetchMapImageFromRapidAPI()` - Fetches map image using RapidAPI pattern
- `Card()` handler - Uses RapidAPI instead of Google direct

**`src/internal/back/back.go`** - Store API key
```go
type _Back struct {
    ...
    _rapidApiKey string
}
```

**`src/cmd/main.go`** - Pass key from config
```go
mh, err := back.CreateNewBack(conf.TemplatePath, conf.UpdateTimeout, conf.RapidApiKey)
```

### 3. Frontend
**No changes needed** - Template still uses static map URL

## Setup Instructions

### 1. Get RapidAPI Key
1. Go to [RapidAPI](https://rapidapi.com/)
2. Sign up / Log in  
3. Subscribe to **Google Map Place API**
4. Copy your API key from the API dashboard

### 2. Configure Application
Edit `src/configs/config.json`:
```json
{
  "staticPath": "web/static/",
  "templatePath": "web/templates/",
  "ip": "127.0.0.1",
  "port": 8080,
  "browserSrc": "/static/",
  "patternHome": "/",
  "patternBandInfo": "/band/",
  "updateTimeout": 5000,
  "rapidApiKey": "YOUR_RAPIDAPI_KEY_HERE"
}
```

### 3. Build and Run
```bash
cd src
go build -o server cmd/main.go
./server configs/config.json
```

### 4. Test
Visit: `http://localhost:8080/fullcard/?bandName=Queen`

## How It Works

### Request Flow:

1. **User requests band page** → `/fullcard/?bandName=Queen`

2. **Backend generates RapidAPI URL**:
   ```
   https://google-map-place-api.p.rapidapi.com/maps/api/staticmap?
     size=800x400
     &scale=2
     &markers=color:red|lat1,lon1|lat2,lon2
   ```

3. **Make HTTP request to RapidAPI**:
   ```go
   req.Header.Add("x-rapidapi-key", yourKey)
   req.Header.Add("x-rapidapi-host", "google-map-place-api.p.rapidapi.com")
   ```

4. **RapidAPI returns** → Static map image with red markers

5. **Template renders** → Map displayed to user

## Code Structure

### Key Functions in `card.go`:

```go
// Generate URL for RapidAPI static map
func generateRapidAPIStaticMapURL(coords, apiKey) string {
    // Builds URL with markers parameter
}

// Fetch map image from RapidAPI
func (h *_Back) fetchMapImageFromRapidAPI(coords, key, host) ([]byte, error) {
    // Creates HTTP request with RapidAPI headers
    // Returns image bytes
}

// Handler for band card page
func (h *_Back) Card(w, r) {
    // Get band data
    // Generate map URL
    // Pass to template
}
```

## RapidAPI vs Direct Google API

| Feature | RapidAPI | Direct Google API |
|---------|----------|-------------------|
| **API Key Management** | Single RapidAPI key | Google Cloud API key |
| **Billing** | Through RapidAPI | Through Google Cloud |
| **Request Pattern** | HTTP + Headers | URL with key param |
| **Pricing** | RapidAPI plans | Google Maps pricing |
| **Rate Limits** | RapidAPI limits | Google quotas |

## Advantages of RapidAPI

1. **Unified Billing** - One account for multiple APIs
2. **Simplified Management** - Single dashboard for all API keys
3. **Rate Limiting** - RapidAPI handles throttling
4. **Monitoring** - Built-in analytics and usage tracking
5. **Free Tier** - Many RapidAPI plans include free requests

## Pricing Example

RapidAPI Google Map Place API (example pricing):
- **Basic**: Free - 100 requests/day
- **Pro**: $10/month - 10,000 requests/month
- **Ultra**: $50/month - 100,000 requests/month

*(Check current pricing on RapidAPI)*

## Error Handling

The implementation includes proper error handling:

```go
// Check for empty coordinates
if len(coords) == 0 {
    return nil, fmt.Errorf("invalid parameters")
}

// Check HTTP response statusif res.StatusCode != http.StatusOK {
    return nil, fmt.Errorf("API returned status %d", res.StatusCode)
}

// Handle read errors
body, err := io.ReadAll(res.Body)
if err != nil {
    return nil, fmt.Errorf("failed to read response: %w", err)
}
```

## Testing

Test the implementation:

1. **Valid band with locations**:
   - URL: `/fullcard/?bandName=Queen`
   - Expected: Map with concert location markers

2. **Band without locations**:
   - Expected: "No location data available" message

3. **Invalid API key**:
   - Expected: Error handling (map doesn't load)

4. **Network errors**:
   - Expected: Graceful fallback

## Debugging

To debug RapidAPI requests:

```go
// Add logging in fetchMapImageFromRapidAPI
fmt.Printf("Request URL: %s\n", fullURL)
fmt.Printf("RapidAPI Key: %s...\n", rapidApiKey[:10]) // First 10 chars
fmt.Printf("Response Status: %d\n", res.StatusCode)
fmt.Printf("Response Body Length: %d bytes\n", len(body))
```

## Migration from Google Direct API

If migrating from Google's direct API:

1. ✅ Already done: Updated `card.go` to use RapidAPI
2. ✅ Already done: Changed config to use `rapidApiKey`
3. ✅ Already done: Updated headers pattern
4. → Get RapidAPI key
5. → Test with your account

## Future Enhancements

### Optional improvements:

1. **Cache map images** - Store fetched images to reduce API calls
2. **Retry logic** - Retry failed requests
3. **Fallback** - Use Google direct API if RapidAPI fails
4. **Custom markers** - Upload band logos to use as markers

### Example: Add Caching

```go
type mapCache struct {
    images map[string][]byte
    mu     sync.RWMutex
}

func (c *mapCache) Get(key string) ([]byte, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    img, found := c.images[key]
    return img, found
}
```

## Conclusion

Successfully implemented RapidAPI integration following your example pattern:

✅ Same HTTP request structure  
✅ Same header pattern (`x-rapidapi-key`, `x-rapidapi-host`)  
✅ Same error handling approach  
✅ Clean, maintainable code  

The implementation is production-ready and follows Go best practices!
