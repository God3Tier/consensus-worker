package controller

import (
	"consensus/src/schedule"
)

func (i impl) GetState() map[int]*schedule.Schedule {
	return i.schedules
}
