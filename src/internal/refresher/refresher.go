package refresher

import (
	"sync"

	"groupie-tracker/internal/utils"
)

const (
	_STATUS_RUN = int(iota)
	_STATUS_SLEEP
	_RUN_TASK = bool(true)
)

// ---------------------------------------------------------------------------------------|

type Mutex = sync.Mutex

type _taskCtrl struct {
	_needUpdate  chan bool
	_status      int
	_err         error
	_mTask       *Mutex
	_mDataUpdate *Mutex
}

type RefresherArgs struct {
	Templates                             *map[string]string
	Base                                  *utils.Base
	TemplatePath, ArtistsAPI, RelationAPI string
	MTemplate, MBase                      *Mutex
}

type Refresher struct {
	_ctrlTemplates _taskCtrl
	_ctrlBase      _taskCtrl
}

// ---------------------------------------------------------------------------------------|

func CreateNewRefresher(args RefresherArgs) Refresher {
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
	}

	newRefresher._ctrlTemplates._needUpdate <- _RUN_TASK
	newRefresher._ctrlBase._needUpdate <- _RUN_TASK

	go taskTemplates(args.Templates, args.TemplatePath, &newRefresher._ctrlTemplates)
	go taskBase(args.Base, args.ArtistsAPI, args.RelationAPI, &newRefresher._ctrlBase)

	return newRefresher
}

// ---------------------------------------------------------------------------------------|

func (r *Refresher) UpdateTemplates() (err error) {
	r._ctrlTemplates._mDataUpdate.Lock()
	err = r._ctrlTemplates._err

	if r._ctrlTemplates._status == _STATUS_SLEEP {
		r._ctrlTemplates._needUpdate <- _RUN_TASK
		r._ctrlTemplates._status = _STATUS_RUN
	}
	r._ctrlTemplates._mDataUpdate.Unlock()

	return
}

// ---------------------------------------------------------------------------------------|

func (r *Refresher) UpdateBase() (err error) {
	r._ctrlBase._mDataUpdate.Lock()
	err = r._ctrlBase._err

	if r._ctrlBase._status == _STATUS_SLEEP {
		r._ctrlBase._needUpdate <- _RUN_TASK
		r._ctrlBase._status = _STATUS_RUN
	}
	r._ctrlBase._mDataUpdate.Unlock()

	return
}
