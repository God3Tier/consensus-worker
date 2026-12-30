package worker

import (
	"consensus/src/model"
	"consensus/src/natsqueue"
	"context"
)

type Controller interface {
	SendTasks(msg model.MessageWorker) error
	ReceiveTask()
	RegisterWorker(id int, channel chan string)
}

func New(channel chan model.Metadata, ctx context.Context, writer natsqueue.Writer) Controller {
	return impl{
		channel:         channel,
		ctx:             ctx,
		scheduleChannel: make(map[int]chan string),
		writer:          writer,
	}
}
