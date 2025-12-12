package refresher

import (
	"groupie-tracker/internal/utils"
	"html/template"
)

//--------------------------------------------------------------------------------------|

func taskTemplates(tmplHolder **template.Template, Path string, taskCtrl *_taskCtrl) {
	for {
		<-taskCtrl._needUpdate

		freshTemplates, err := updateTemplates(Path)

		taskCtrl._mDataUpdate.Lock()
		if freshTemplates != nil {
			*tmplHolder = freshTemplates
		}
		taskCtrl._mDataUpdate.Unlock()

		taskCtrl._mDataUpdate.Lock()
		taskCtrl._err = err
		taskCtrl._status = _STATUS_SLEEP
		taskCtrl._mDataUpdate.Unlock()
	}
}

//--------------------------------------------------------------------------------------|

func updateTemplates(templatesPath string) (*template.Template, error) {
	funcMap := template.FuncMap{
		"Seq":            utils.Seq,
		"FormatLocation": utils.FormatLocation,
		"Json":           utils.Json,
	}
	t := template.New("").Funcs(funcMap)
	return t.ParseGlob(templatesPath + "*.html")
}
