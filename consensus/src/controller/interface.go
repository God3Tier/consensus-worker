package controller

import (
	"consensus/src/model"
	"consensus/src/schedule"
	"consensus/src/worker"
	"context"
)

// TOOD: Add context when postgres gets involved
type Ctr interface {
	CheckForCompletion(completedChannel chan string, id int)
	AddSchedule(sched model.YamlFile) (chan string, int, error)
	GetState() map[int]*schedule.Schedule
}

type impl struct {
	schedules map[int]*schedule.Schedule
	worker    worker.Controller
	ctx       context.Context
}

func New(worker worker.Controller, ctx context.Context) Ctr {
    return impl{
        schedules: make(map[int]*schedule.Schedule),
        worker: worker, 
        ctx: ctx,
    }
}