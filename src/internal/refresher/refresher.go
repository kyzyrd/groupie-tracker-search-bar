package refresher

import (
	"groupie-tracker/internal/utils"
)

const (
	_STATUS_RUN = int(iota)
	_STATUS_SLEEP
	_RUN_TASK = bool(true)
)

type Mutex = int

type RefresherArgs struct {
	Templates                             *map[string]string
	Base                                  *utils.Base
	TemplatePath, ArtistsAPI, RelationAPI string
	MTemplate, MBase                      *Mutex
}

type _taskCtrl struct {
	_needUpdate chan bool
	_status     int
	_err        error
	_mTask      *Mutex
	_mUpdate    *Mutex
}

type Refresher struct {
	_refreshTemplates _taskCtrl
	_refreshBase      _taskCtrl
}

func CreateNewRefresher(args RefresherArgs) Refresher {
	newRefresher := Refresher{
		_refreshTemplates: _taskCtrl{
			_needUpdate: make(chan bool),
			_status:     _STATUS_SLEEP,
			_err:        nil,
		},
		_refreshBase: _taskCtrl{
			_needUpdate: make(chan bool),
			_status:     _STATUS_SLEEP,
			_err:        nil,
		},
	}

	// go refresher for templates
	go taskTemplates(args.Templates, args.TemplatePath, &newRefresher._refreshTemplates)
	// go refresher for basef
	// go taskTemplates(args.Templates, args.TemplatePath, &newRefresher._refreshTemplates)

	return newRefresher
}

func (r *Refresher) UpdateTemplates() (err error) {
	// lock r._refreshtemplate.m
	if r._refreshTemplates._err != nil {
		err = r._refreshTemplates._err
	}

	if r._refreshTemplates._status == _STATUS_SLEEP {
		r._refreshTemplates._needUpdate <- _RUN_TASK
		r._refreshBase._status = _STATUS_RUN
	}
	// unlock r._refreshtemplate.m

	return
}

// ---------------------------------------------------------------------------------------|

func (r *Refresher) UpdateBase() (err error) {
	// lock r._refreshBase.m
	if r._refreshBase._err != nil {
		err = r._refreshBase._err
	}

	if r._refreshBase._status == _STATUS_SLEEP {
		r._refreshTemplates._needUpdate <- _RUN_TASK
		r._refreshBase._status = _STATUS_RUN
	}
	// unlock r._refreshBase.m

	return
}

// ---------------------------------------------------------------------------------------|

func taskBase() {
}

// ---------------------------------------------------------------------------------------|

func updateBase(base *utils.Base, artistsAPI, relationAPI string) error {
	artists, relations, err := loadData(artistsAPI, relationAPI)
	if err != nil {
		return err
	}

	freshBase := make(utils.Base)
	fillBase(&freshBase, artists, relations)

	// lock MBase
	*base = freshBase
	// unlock MBase

	return nil
}

// ---------------------------------------------------------------------------------------|

func loadData(artistsAPI, relationAPI string) ([]utils.Artist, []utils.Relation, error) {
	var artists []utils.Artist
	var relations []utils.Relation

	err := utils.GetAPI("https://groupietrackers.herokuapp.com/api/artists", &artists)
	if err != nil {
		return nil, nil, err
	}
	err = utils.GetAPI("https://groupietrackers.herokuapp.com/api/relation", &relations)
	if err != nil {
		return nil, nil, err
	}

	return artists, relations, nil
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

		(*base)[newBand.ID] = newBand
	}
}
