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
	Artists   []utils.Artist
	Locations struct {
		Index []utils.Location `json:"index"`
	}
	Dates struct {
		Index []utils.Dates `json:"index"`
	}
	Relations struct {
		Index []utils.Relation `json:"index"`
	}
}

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
	err := getAPI(APIs._artistsAPI, &rawData.Artists)
	if err != nil {
		log.Printf("[ERROR] Failed to fetch artists: %v", err)
		return rawDataAPI{}, err
	}
	err = getAPI(APIs._locationsAPI, &rawData.Locations)
	if err != nil {
		log.Printf("[ERROR] Failed to fetch locations: %v", err)

		return rawDataAPI{}, err
	}
	err = getAPI(APIs._datesAPI, &rawData.Dates)
	if err != nil {
		log.Printf("[ERROR] Failed to fetch dates: %v", err)

		return rawDataAPI{}, err
	}
	err = getAPI(APIs._relationsAPI, &rawData.Relations)
	if err != nil {
		log.Printf("[ERROR] Failed to fetch relations: %v", err)
		return rawDataAPI{}, err
	}

	return rawData, nil
}

//--------------------------------------------------------------------------------------|

func fillBase(base *utils.Base, rawData rawDataAPI) {
	locMap := make(map[int]utils.Location)
	for _, l := range rawData.Locations.Index {
		locMap[l.ID] = l
	}

	dateMap := make(map[int]utils.Dates)
	for _, d := range rawData.Dates.Index {
		dateMap[d.ID] = d
	}

	relMap := make(map[int]utils.Relation)
	for _, r := range rawData.Relations.Index {
		relMap[r.ID] = r
	}

	for _, artist := range rawData.Artists {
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
