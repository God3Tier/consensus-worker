package consensus

import (
	"consensus/src/schedule"
	"consensus/src/yamlmodel"
)

type Engine interface {
	InitBatch(tasks []yamlmodel.JobTasks) error
	ExecuteBatch()
}

func New() Impl {
	return Impl{
		Schdeule: schedule.Init_schedule(),
	}
}
