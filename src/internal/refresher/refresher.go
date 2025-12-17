package refresher

import (
	"html/template"
	"sync"
	"time"

	"groupie-tracker/internal/utils"
)

//--------------------------------------------------------------------------------------|

const (
	_STATUS_RUN = int(iota)
	_STATUS_SLEEP
	_RUN_TASK = bool(true)
)

//--------------------------------------------------------------------------------------|

type Mutex = sync.RWMutex

type _taskCtrl struct {
	_needUpdate  chan bool
	_status      int
	_err         error
	_mTask       *Mutex
	_mDataUpdate *Mutex
}

type RefresherArgs struct {
	Templates        **template.Template
	Base             *utils.Base
	UpdateTimeout    int64
	TemplatePath     string
	ArtistsAPI       string
	LocationsAPI     string
	DatesAPI         string
	RelationAPI      string
	RapidApiKey      string
	MTemplate, MBase *Mutex
}

type Refresher struct {
	_ctrlTemplates        _taskCtrl
	_ctrlBase             _taskCtrl
	_updateTimeout        int64
	_lastCallTemplateTime int64
	_lastCallBaseTime     int64
}

type reqAPIs struct {
	_artistsAPI   string
	_locationsAPI string
	_datesAPI     string
	_relationsAPI string
	_rapidApiKey  string
}

//--------------------------------------------------------------------------------------|

func CreateNewRefresher(args RefresherArgs) *Refresher {
	curTime := time.Now().UnixMilli()

	newRefresher := Refresher{
		_ctrlTemplates: _taskCtrl{
			_needUpdate:  make(chan bool, 2),
			_status:      _STATUS_RUN,
			_err:         nil,
			_mTask:       &Mutex{},
			_mDataUpdate: args.MTemplate,
		},
		_ctrlBase: _taskCtrl{
			_needUpdate:  make(chan bool, 2),
			_status:      _STATUS_RUN,
			_err:         nil,
			_mTask:       &Mutex{},
			_mDataUpdate: args.MBase,
		},
		_lastCallTemplateTime: curTime,
		_lastCallBaseTime:     curTime,
		_updateTimeout:        args.UpdateTimeout,
	}

	newRefresher._ctrlTemplates._needUpdate <- _RUN_TASK
	newRefresher._ctrlBase._needUpdate <- _RUN_TASK

	go taskTemplates(args.Templates, args.TemplatePath, &newRefresher._ctrlTemplates)
	apis := reqAPIs{
		_artistsAPI:   args.ArtistsAPI,
		_locationsAPI: args.LocationsAPI,
		_datesAPI:     args.DatesAPI,
		_relationsAPI: args.RelationAPI,
		_rapidApiKey:  args.RapidApiKey,
	}
	go taskBase(args.Base, apis, &newRefresher._ctrlBase)

	return &newRefresher
}

//--------------------------------------------------------------------------------------|

func (r *Refresher) UpdateTemplates() (err error) {
	if time.Now().UnixMilli() < r._lastCallTemplateTime+r._updateTimeout {
		return nil
	}
	r._lastCallTemplateTime = time.Now().UnixMilli()

	r._ctrlTemplates._mDataUpdate.Lock()
	err = r._ctrlTemplates._err

	if r._ctrlTemplates._status == _STATUS_SLEEP {
		r._ctrlTemplates._needUpdate <- _RUN_TASK
		r._ctrlTemplates._status = _STATUS_RUN
	}
	r._ctrlTemplates._mDataUpdate.Unlock()

	return
}

//--------------------------------------------------------------------------------------|

func (r *Refresher) UpdateBase() (err error) {
	if time.Now().UnixMilli() < r._lastCallBaseTime+r._updateTimeout {
		return nil
	}
	r._lastCallBaseTime = time.Now().UnixMilli()

	r._ctrlBase._mDataUpdate.Lock()
	err = r._ctrlBase._err

	if r._ctrlBase._status == _STATUS_SLEEP {
		r._ctrlBase._needUpdate <- _RUN_TASK
		r._ctrlBase._status = _STATUS_RUN
	}
	r._ctrlBase._mDataUpdate.Unlock()

	return
}
