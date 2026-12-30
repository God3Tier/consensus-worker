package controller

import (
	"consensus/src/model"
	"consensus/src/schedule"
)

func (i impl) AddSchedule(sched model.YamlFile) (chan string, int, error) {
	schedule := schedule.InitSchedule(sched.Name)
	err := schedule.InitBatch(sched.Tasks)
	if err != nil {
		return nil, -1, err
	}

	completedChannel := make(chan string)
	id := len(i.schedules) + 1
	i.worker.RegisterWorker(id, completedChannel)
	i.schedules[id] = &schedule

	return completedChannel, id, nil
}
