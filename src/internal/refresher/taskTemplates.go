package refresher

import (
	"fmt"
	"os"
)

func taskTemplates(files *map[string]string, Path string, taskCtrl *_taskCtrl) {
	for {
		<-taskCtrl._needUpdate

		fmt.Printf("taskTemplates\n")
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

	fmt.Printf("call\n")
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
		// if templ.Name() == "index.html" {
		// 	fmt.Print(string(data))
		// }
		freshTemplates[templ.Name()] = string(data)
	}

	return freshTemplates, nil
}
