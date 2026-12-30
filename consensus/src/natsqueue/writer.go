package natsqueue

import (
	"consensus/src/model"
	"encoding/json"

	"github.com/nats-io/nats.go"
)

type Writer struct {
	nc *nats.Conn
}

func (w *Writer) SendTask(msg model.MessageWorker) error  {
	rawMsg, err := json.Marshal(msg)
	if err != nil {
		return err 
	}
	w.nc.Publish("worker.state", rawMsg)
	return nil 
}