# Groupie Tracker

A Go web application that displays band information, with preview and detailed views, using data fetched from an external API.

---

## Features

* Band preview cards on the homepage
* Detailed band pages with:
  - Members
  - Creation date
  - First album
  - Locations
  - Dates
  - Concert dates and locations
* Automatic refresh for templates and data (configurable interval)
* Static assets served from a specified directory
* **Secure Templating**: Uses Go's `html/template` package to ensure safety against XSS attacks.

---

## Installation

### Prerequisites

- Go 1.16+
- `config.json` in the project root with required settings

### Setup

```bash
# Clone the repository
git clone https://01.tomorrow-school.ai/git/dkyzyr/groupie-tracker
cd groupie-tracker/src
```

Ensure `config.json` is present in the root folder.

---

## Usage

```bash
cd src
go run cmd/main.go configs/config.json
```

- Homepage: `http://<ip>:<port>/` — band preview cards  
- Band details:  
  `http://<ip>:<port>/fullcard?bandName=<band-name>`

---

## Configuration

`config.json` example:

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
|   ├── main.go                   # Entry point
├── configs/
|   ├── config.json               # Configuration
├── internal/
│   ├── back/                     # HTTP handling & rendering
│   │   ├── home.go               # Homepage rendering
│   │   ├── card.go               # Detailed band cards
│   │   └── back.go               # Core handler & data logic
│   ├── refresher/                # Periodic updates
│   │   ├── refresher.go          # Refresher logic
│   │   ├── taskBase.go           # API data fetching
│   │   └── taskTemplates.go      # Template loading
│   └── utils/                    # Helpers & data models
│       ├── funcs.go              # API calls, error handling
│       └── structs.go            # Config, band, API response models
└── web/
    ├── static/                   # CSS, images, etc.
    └── templates/                # HTML templates (index, bandcard, previewcard, error)
```

---

## API Integration

- **Artists API**:    [https://groupietrackers.herokuapp.com/api/artists](https://groupietrackers.herokuapp.com/api/artists)  
- **Locations API**:  [https://groupietrackers.herokuapp.com/api/locations](https://groupietrackers.herokuapp.com/api/locations)  
- **Dates API**:      [https://groupietrackers.herokuapp.com/api/dates](https://groupietrackers.herokuapp.com/api/dates)  
- **Relations API**:  [https://groupietrackers.herokuapp.com/api/relation](https://groupietrackers.herokuapp.com/api/relation)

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