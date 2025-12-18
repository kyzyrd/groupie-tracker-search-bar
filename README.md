# Groupie Tracker

A Go web application that displays band information, with preview and detailed views, using data fetched from an external API.

---

## Features

* **Advanced Filtering**:
  * Dual-handle range sliders for *Creation Date* and *First Album Year*.
  * Filter by *Member Count*.
  * Location-based filtering for concert venues.
* **Smart Search**: Search-as-you-type functionality with debouncing and a categorized results dropdown.
* **Band Details**:
  * Detailed artist profiles with member lists and discography.
  * **Interactive Maps**: Visualization of concert locations using **Yandex Static Maps**.
* **Geocoding Engine**:
  * Powered by **OpenStreetMap Nominatim** to convert text locations into geographic coordinates.
  * **Persistent Caching**: Unlike simple in-memory caches, this app saves all discovered coordinates to `data/cache.json` upon exit (**Graceful Shutdown**), preventing redundant API calls on the next run.
  * **Rate Limiting**: Strict **1.1s delay** between geocoding requests to comply with Nominatim usage policies.
* **Resilient Architecture**:
  * Background data and template refreshing "on the fly" without restarting the server.
  * Thread-safe data management using RWMutex.

---

## Installation

### Prerequisites

- Go 1.16+
- `configs/config.json` in the project root

### Setup

```bash
# Clone the repository
git clone https://01.tomorrow-school.ai/git/dkyzyr/groupie-tracker
```

---

## Usage

Run the server using the configuration file:

```bash
cd src
go run cmd/server/main.go configs/config.json
```

- Homepage: `http://localhost:8080/`
- Band details: `http://localhost:8080/fullcard?bandName=<band-name>`

---

## Configuration

`configs/config.json` example:

```json
{
  "staticPath": "web/static/",
  "templatePath": "web/static/templates/",
  "ip": "127.0.0.1",
  "port": 8080,
  "browserSrc": "/src/",
  "patternHome": "/",
  "patternBandInfo": "/band/",
  "updateTimeout": 5000
}
```

---

## Project Structure

```
groupie-tracker/
├── cmd/
│   └── server/
│       └── main.go           # Entry point
├── configs/
│   └── config.json           # Configuration
├── data/
│   └── cache.json            # Cached coordinates
├── internal/
│   ├── back/                 # HTTP handlers (search, home, card)
│   ├── refresher/            # Background data fetching & geocoding task
│   └── utils/                # Geocoder, struct definitions, helpers
└── web/
    └── static/               # CSS (Dark theme, responsive) and HTML templates
```

---

## API Integration

- **Artists API**:    [https://groupietrackers.herokuapp.com/api/artists](https://groupietrackers.herokuapp.com/api/artists)  
- **Locations API**:  [https://groupietrackers.herokuapp.com/api/locations](https://groupietrackers.herokuapp.com/api/locations)  
- **Dates API**:      [https://groupietrackers.herokuapp.com/api/dates](https://groupietrackers.herokuapp.com/api/dates)  
- **Relations API**:  [https://groupietrackers.herokuapp.com/api/relation](https://groupietrackers.herokuapp.com/api/relation)

---

## Geocoding & Maps

The application automatically converts concert location strings (e.g., "new_york-usa") into geographic coordinates (Lat/Lon).

### How it Works

1. **Request**: When a user opens a band card, the system checks if coordinates for its locations exist in the cache.

2. **Processing**: If missing, it queries Nominatim with built-in normalization and aliases (e.g., fixing "usa" to specific regions as defined in `geocoder.go`).

3. **Persistence**: Coordinates are stored in a global safe-map. When the application receives a termination signal (SIGINT/SIGTERM), it automatically triggers `utils.SaveCache` to write data to `data/cache.json`.

4. **Visualization**: The coordinates are used to build a **Yandex Static Maps URL**, displaying all concert points on a single map image.
---
## Error Handling
The application employs a robust error management strategy:

1. **Startup Phase**: Validates `config.json`, port availability, and template paths. Critical failures stop the server with a descriptive log.

2. **HTTP Runtime**: All handlers route errors through a centralized `h.error(w, status, message)` method, rendering a custom `error.html` page.

3. **Graceful Shutdown**: Intercepts system interrupts to ensure the geocoding cache is successfully flushed to disk before the process ends.