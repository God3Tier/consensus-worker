package consensus

import (
	"cmp"
	"consensus/src/schedule"
	"consensus/src/yamlmodel"
	"slices"
)

type Impl struct {
	Schdeule  schedule.Schedule
	Completed []string
}

func (i Impl) InitBatch(tasks []yamlmodel.JobTasks) error {
	slices.SortFunc(tasks, func(a, b yamlmodel.JobTasks) int {
		return cmp.Compare(len(a.Dependencies), len(b.Dependencies))
	})
	
	for _, task := range tasks {
		err := i.Schdeule.AddNode(task)
		if err != nil {
			return err
		}
	}

	return nil
}

func (i Impl) RegisterCompletedNode(name string) ([]*schedule.Node, error) {
	res, err := i.Schdeule.ExecutableNodes(name) 

	if err != nil {
		return nil, schedule.NodeDoesntExistError
	}

	return res, nil
}

func (i Impl) ExecuteBatch() {
	
}
