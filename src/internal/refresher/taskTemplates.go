package refresher

import (
	"os"
)

func taskTemplates(files *map[string]string, Path string, taskCtrl *_taskCtrl) {
	for {
		<-taskCtrl._needUpdate

		freshTemplates, err := updateTemplates(Path)

		taskCtrl._mDataUpdate.Lock()
		if freshTemplates != nil {
			*files = freshTemplates
		}
		taskCtrl._mDataUpdate.Unlock()

		taskCtrl._mDataUpdate.Lock()
		taskCtrl._err = err
		taskCtrl._status = _STATUS_SLEEP
		taskCtrl._mDataUpdate.Unlock()
	}
}

// ---------------------------------------------------------------------------------------|

func updateTemplates(templatesPath string) (map[string]string, error) {
	freshTemplates := make(map[string]string)

	templatesDir, err := os.ReadDir(templatesPath)
	if err != nil {
		return nil, err
	}

	for _, templ := range templatesDir {
		if templ.IsDir() {
			continue
		}
		data, err := os.ReadFile(templatesPath + templ.Name())
		if err != nil {
			return nil, err
		}
		freshTemplates[templ.Name()] = string(data)
	}

	return freshTemplates, nil
}
