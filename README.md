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
  * **Persistent Caching**: Saves all discovered coordinates to `data/cache.json` upon exit (**Graceful Shutdown**), preventing redundant API calls on the next run.
  * **Rate Limiting**: Strict **1.1s delay** between geocoding requests to comply with Nominatim usage policies.
* **Resilient Architecture**:
  * Background data fetching at startup.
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
cd groupie-tracker
```

---

## Usage

Run the server using the configuration file:

```bash
cd src
go run cmd/server/main.go configs/config.json
```

- Homepage: `http://localhost:8080/`
- Band details: `http://localhost:8080/band?id=<band-id>`

---

## Configuration

`configs/config.json` example:

```json
{
    "port": 8080,
    "staticPath": "./web/static",
    "templatePath": "./web/templates/",
    "browserSrc": "/static/",
    "updateTimeout": 3600000,
    "cachePath": "./data/cache.json",
    "api_urls": {
        "artists": "https://groupietrackers.herokuapp.com/api/artists",
        "locations": "https://groupietrackers.herokuapp.com/api/locations",
        "dates": "https://groupietrackers.herokuapp.com/api/dates",
        "relation": "https://groupietrackers.herokuapp.com/api/relation"
    }
}
```

---

## Project Structure

```
groupie-tracker/
├── cmd/server/
│   └── main.go               # Entry point
├── configs/
│   └── config.json           # Configuration
├── data/
│   └── cache.json            # Cached coordinates
├── internal/
│   ├── api/                  # API client and geocoder
│   ├── filters/              # Filter utilities
│   ├── handlers/             # HTTP handlers (home, card, search)
│   ├── models/               # Data models
│   └── service/              # Data refresher and bounds computation
└── web/
    ├── static/               # CSS, JS, and static assets
    └── templates/            # HTML templates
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

1. **Request**: When data is fetched, the system checks if coordinates for locations exist in the cache.

2. **Processing**: If missing, it queries Nominatim with normalization (e.g., formatting locations).

3. **Persistence**: Coordinates are stored in a thread-safe map. On termination (SIGINT/SIGTERM), it saves to `data/cache.json`.

4. **Visualization**: Coordinates build a **Yandex Static Maps URL**, displaying concert points on a single map image.

---

## Error Handling
The application employs a robust error management strategy:

1. **Startup Phase**: Validates `config.json`. Critical failures stop the server with a descriptive log.

2. **HTTP Runtime**: Handlers route errors through a centralized error method, rendering a custom `error.html` page.

3. **Graceful Shutdown**: Intercepts system interrupts to flush the geocoding cache to disk before exit.