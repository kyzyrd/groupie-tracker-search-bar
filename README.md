# Groupie Tracker

A Go web application that displays band information, with preview and detailed views, using data fetched from an external API.

---

## Features

* Band preview cards on the homepage
* Detailed band pages with:
  - Members
  - Creation date
  - First album
  - Concert dates and locations
* Automatic refresh for templates and data (configurable interval)
* Static assets served from a specified directory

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
go run cmd/main.go config/config.json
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
├── main.go                      # Entry point
├── internal/
│   ├── masterhandler/           # HTTP handling & rendering
│   │   ├── home.go               # Homepage rendering
│   │   ├── card.go               # Detailed band cards
│   │   └── masterhandler.go      # Core handler & data logic
│   ├── refresher/               # Periodic updates
│   │   ├── refresher.go          # Refresher logic
│   │   ├── taskBase.go           # API data fetching
│   │   └── taskTemplates.go      # Template loading
│   └── utils/                   # Helpers & data models
│       ├── funcs.go              # API calls, error handling
│       └── structs.go            # Config, band, API response models
└── web/
    ├── static/                   # CSS, images, etc.
    └── templates/                # HTML templates (index, bandcard, previewcard, error)
```

---

## API Integration

- **Artists API**: [https://groupietrackers.herokuapp.com/api/artists](https://groupietrackers.herokuapp.com/api/artists)  
- **Relations API**: [https://groupietrackers.herokuapp.com/api/relation](https://groupietrackers.herokuapp.com/api/relation)

---

## Notes

* Ensure `web/templates/` contains:
  - `index.html`
  - `previewcard.html`
  - `bandcard.html`
  - `error.html`
* `updateTimeout` in `config.json` is in milliseconds