# Groupie Tracker

A Go web application that displays band information, with preview and detailed views, using data fetched from an external API.

---

## Features

* **Modern Dark UI**: A sleek, responsive dark theme styled with **Poppins** typography.
* **Advanced Filtering**:
  * Dual-handle range sliders for *Creation Date* and *First Album Year*.
  * Custom checkbox interface for *Member Count*.
  * Multi-select logic for *Locations*.
* **Smart Search**: Debounced search bar with instant dropdown results.
* **Band Details**:
  * Rich profile with members, history, and album info.
  * **Interactive Google Maps**: Direct links to concert locations on Google Maps using precise coordinates.
* **Geocoding Engine**:
  * Powered by **OpenStreetMap Nominatim** (No API Key required).
  * **Asynchronous Processing**: Geocoding runs in the background to ensure fast startup.
  * **Rate Limiting**: Strict 1.1s delay between requests to comply with Nominatim usage policies.
  * **Smart Caching**: In-memory caching to minimize redundant API calls.
* **Resilient Architecture**:
  * Automatic data refreshing found in `refresher/`.
  * Secure templating and error handling.

---

## Installation

### Prerequisites

- Go 1.16+
- `configs/config.json` in the project root

### Setup

```bash
# Clone the repository
git clone https://01.tomorrow-school.ai/git/dkyzyr/groupie-tracker
cd groupie-tracker/src
```

---

## Usage

Run the server using the configuration file:

```bash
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
  "templatePath": "web/templates/",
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
├── internal/
│   ├── back/                 # HTTP handlers (search, home, card)
│   ├── refresher/            # Background data fetching & geocoding task
│   └── utils/                # Geocoder, struct definitions, helpers
└── web/
    ├── static/               # CSS (Dark theme, responsive)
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

The application automatically converts concert location strings (e.g., "new_york-usa") into geographic coordinates (Lat/Lon) to provide direct Google Maps links.

### How it Works

1.  **Provider**: Uses **OpenStreetMap Nominatim** API.
2.  **Background Process**: Geocoding happens in a separate goroutine (`taskBase.go`) so it never blocks the UI.
3.  **Rate Limiting**: A strict **1.1-second delay** is enforced between every request to respect API limits.
4.  **Normalization**: Location aliases (e.g., "netherlands_antilles" -> "Curaçao") are handled automatically.

---
## Error Handling
The application uses a **two-level error handling strategy**:
1. **Startup phase (``main.go``, config loading, initial setup)**
* Any fatal error stops the application (```utils.CheckErr```).
* Example: missing ```config.json```, invalid port, or template path.
2. **HTTP request handling (```back```)**
* All handlers return errors through a centralized ```h.error(w, status, message)``` method.
* If a template or data is missing, the server returns the proper HTTP status (e.g., 404, 500).
3. **Global panic recovery**
* Catches any panic during request processing.
* Logs the error and stack trace.

## Notes

* `updateTimeout` in `config.json` is in milliseconds