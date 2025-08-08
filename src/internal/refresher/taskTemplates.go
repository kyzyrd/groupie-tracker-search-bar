package refresher

import "os"

func taskTemplates(files *map[string]string, Path string, taskCtrl *_taskCtrl) {
	for {
		<-taskCtrl._needUpdate

		freshTemplates, err := updateTemplates(Path)

		// lock taskCtrl._mUpdate
		if err == nil {
			*files = freshTemplates
		}
		// unlock taskCtrl._mUpdate

		// lock taskCtrl._mTask
		taskCtrl._err = err
		taskCtrl._status = _STATUS_SLEEP
		// unlock taskCtrl._mTask
	}
}

// ---------------------------------------------------------------------------------------|

func updateTemplates(templatesPath string) (map[string]string, error) {
	freshTemplates := make(map[string]string)

	templatesDir, err := os.ReadDir(templatesPath)
	if err != nil {
		return nil, err
	}

	for _, template := range templatesDir {
		if template.IsDir() {
			continue
		}
		data, err := os.ReadFile(templatesPath + template.Name())
		if err != nil {
			return nil, err
		}
		freshTemplates[template.Name()] = string(data)
	}

	return freshTemplates, nil
}
