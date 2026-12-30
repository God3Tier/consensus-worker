package worker

import (
	"consensus/src/model"
	"consensus/src/natsqueue"
	"context"
)

type impl struct {
	channel         chan model.Metadata
	ctx             context.Context
	scheduleChannel map[int]chan string
	writer          natsqueue.Writer
}

func (i impl) SendTasks(msg model.MessageWorker) error {
	return i.writer.SendTask(msg)
}

func (i impl) ReceiveTask() {
	for {
		select {
		case msg := <-i.channel:
			{
				i.scheduleChannel[msg.SchduleID] <- msg.Name
			}
		case _ = <-i.ctx.Done():
			{
				break
			}
		}
	}
}

func (i impl) RegisterWorker(id int, channel chan string) {
	i.scheduleChannel[id] = channel
}
