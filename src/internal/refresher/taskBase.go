package refresher

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"groupie-tracker/internal/utils"
)

//--------------------------------------------------------------------------------------|

type rawDataAPI struct {
	_artists   []utils.Artist
	_locations struct {
		Index []utils.Location `json:"index"`
	}
	_dates struct {
		Index []utils.Dates `json:"index"`
	}
	_relations struct {
		Index []utils.Relation `json:"index"`
	}
}

//--------------------------------------------------------------------------------------|

//--------------------------------------------------------------------------------------|

func taskBase(base *utils.Base, APIs reqAPIs, taskCtrl *_taskCtrl) {
	for {
		<-taskCtrl._needUpdate
		freshBase, err := updateBase(APIs)

		taskCtrl._mDataUpdate.Lock()
		if err == nil {
			*base = freshBase
		}
		taskCtrl._mDataUpdate.Unlock()

		if err == nil {
			go fillCoordinates(base, taskCtrl._mDataUpdate)
		}

		taskCtrl._mDataUpdate.Lock()
		taskCtrl._err = err
		taskCtrl._status = _STATUS_SLEEP
		taskCtrl._mDataUpdate.Unlock()
	}
}

//--------------------------------------------------------------------------------------|

func updateBase(APIs reqAPIs) (utils.Base, error) {
	rawData, err := loadData(APIs)
	if err != nil {
		return nil, err
	}

	freshBase := make(utils.Base)
	fillBase(&freshBase, rawData)

	return freshBase, nil
}

//--------------------------------------------------------------------------------------|

func loadData(APIs reqAPIs) (rawDataAPI, error) {
	rawData := rawDataAPI{}
	err := getAPI(APIs._artistsAPI, &rawData._artists)
	if err != nil {
		log.Printf("[ERROR] Failed to fetch artists: %v", err)
		return rawDataAPI{}, err
	}
	err = getAPI(APIs._locationsAPI, &rawData._locations)
	if err != nil {
		log.Printf("[ERROR] Failed to fetch locations: %v", err)

		return rawDataAPI{}, err
	}
	err = getAPI(APIs._datesAPI, &rawData._dates)
	if err != nil {
		log.Printf("[ERROR] Failed to fetch dates: %v", err)

		return rawDataAPI{}, err
	}
	err = getAPI(APIs._relationsAPI, &rawData._relations)
	if err != nil {
		log.Printf("[ERROR] Failed to fetch relations: %v", err)
		return rawDataAPI{}, err
	}

	return rawData, nil
}

//--------------------------------------------------------------------------------------|

func fillBase(base *utils.Base, rawData rawDataAPI) {
	locMap := make(map[int]utils.Location)
	for _, l := range rawData._locations.Index {
		locMap[l.ID] = l
	}

	dateMap := make(map[int]utils.Dates)
	for _, d := range rawData._dates.Index {
		dateMap[d.ID] = d
	}

	relMap := make(map[int]utils.Relation)
	for _, r := range rawData._relations.Index {
		relMap[r.ID] = r
	}

	for _, artist := range rawData._artists {
		var newBand utils.Band
		newBand.ID = artist.ID
		newBand.Image = artist.Image
		newBand.Name = artist.Name
		newBand.Members = artist.Members
		newBand.CreationDate = artist.CreationDate
		newBand.FirstAlbum = artist.FirstAlbum
		newBand.Coordinates = make(map[string]utils.Coordinate)

		if loc, ok := locMap[newBand.ID]; ok {
			newBand.Locations = loc.Locations
		}
		if date, ok := dateMap[newBand.ID]; ok {
			newBand.ConcertDates = date.Dates
		}
		if rel, ok := relMap[newBand.ID]; ok {
			newBand.DatesLocations = rel.DatesLocations
		}

		(*base)[newBand.Name] = newBand
	}
}

//--------------------------------------------------------------------------------------|

func fillCoordinates(base *utils.Base, mBase *Mutex) {
	vals := []utils.Band{}

	mBase.Lock()
	for _, val := range *base {
		vals = append(vals, val)
	}
	mBase.Unlock()

	for _, val := range vals {
		for _, location := range val.Locations {
			lat, lon, err := utils.GeocodeLocation(location)
			if err != nil {
				log.Printf("[WARN] Geocoding failed for %s (%s): %v", val.Name, location, err)
				continue
			}

			mBase.Lock()
			if entry, ok := (*base)[val.Name]; ok {
				entry.Coordinates[location] = utils.Coordinate{
					Lat: lat,
					Lon: lon,
				}
				(*base)[val.Name] = entry
			}
			mBase.Unlock()

			time.Sleep(1100 * time.Millisecond)
		}
	}
}

//--------------------------------------------------------------------------------------|

func getAPI(url string, data any) error {
	client := http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if err := json.NewDecoder(resp.Body).Decode(data); err != nil {
		return err
	}

	return nil
}
