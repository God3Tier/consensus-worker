package controller

import (
	"consensus/src/model"
	"fmt"
)

func (i impl) CheckForCompletion(completedChannel chan string, id int) {
	for {
		select {
		case _ = <-i.ctx.Done():
			{
				break
			}
		case completed := <-completedChannel:
			{
				messages, err := i.schedules[id].RegisterCompletedNode(completed)
				if err != nil {
					fmt.Printf("UNABLE TO ADD TO SCHEDULE BECAUSE OF %s\n", err)
					continue
				}

				for _, node := range messages {
					i.worker.SendTasks(model.MessageWorker{
						ScheduleID: id,
						Name:       node.Name,
						Type:       node.Type,
						Config:     node.Config,
					})
				}

				if len(i.schedules) == 0 {
					break
				}
			}
		}
	}
}
