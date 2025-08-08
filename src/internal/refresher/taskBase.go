package refresher

import (
	"encoding/json"
	"net/http"

	"groupie-tracker/internal/utils"
)

// ---------------------------------------------------------------------------------------|

func taskBase(base *utils.Base, artistsAPI, relationAPI string, taskCtrl *_taskCtrl) {
	for {
		<-taskCtrl._needUpdate
		freshBase, err := updateBase(artistsAPI, relationAPI)

		taskCtrl._mDataUpdate.Lock()
		if err == nil {
			*base = freshBase
		}
		taskCtrl._mDataUpdate.Unlock()

		taskCtrl._mTask.Lock()
		taskCtrl._err = err
		taskCtrl._status = _STATUS_SLEEP
		taskCtrl._mTask.Unlock()
	}
}

// ---------------------------------------------------------------------------------------|

func updateBase(artistsAPI, relationAPI string) (utils.Base, error) {
	artists, relations, err := loadData(artistsAPI, relationAPI)
	if err != nil {
		return nil, err
	}

	freshBase := make(utils.Base)
	fillBase(&freshBase, artists, relations)

	return freshBase, nil
}

// ---------------------------------------------------------------------------------------|

func loadData(artistsAPI, relationAPI string) ([]utils.Artist, []utils.Relation, error) {
	var artists []utils.Artist
	var relations struct {
		Index []utils.Relation `json:"index"`
	}

	err := getAPI(artistsAPI, &artists)
	if err != nil {
		return nil, nil, err
	}
	err = getAPI(relationAPI, &relations)
	if err != nil {
		return nil, nil, err
	}

	return artists, relations.Index, nil
}

// ---------------------------------------------------------------------------------------|

func fillBase(base *utils.Base, artists []utils.Artist, relations []utils.Relation) {
	var newBand utils.Band

	for _, artist := range artists {
		newBand.ID = artist.ID
		newBand.Image = artist.Image
		newBand.Name = artist.Name
		newBand.Members = artist.Members
		newBand.CreationDate = artist.CreationDate
		newBand.FirstAlbum = artist.FirstAlbum

		for _, relation := range relations {
			if relation.ID == newBand.ID {
				newBand.DatesLocations = relation.DatesLocations
				break
			}
		}

		(*base)[newBand.Name] = newBand
	}
}

// ---------------------------------------------------------------------------------------|

func getAPI(url string, data any) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if err := json.NewDecoder(resp.Body).Decode(data); err != nil {
		return err
	}

	return nil
}
