package natsqueue

import (
	"consensus/src/model"
	"encoding/json"
	"fmt"

	"github.com/nats-io/nats.go"
)

func InitQueue(ipaddr string, channel chan model.Metadata) (*nats.Subscription, Writer, error) {
	nc, err := nats.Connect(ipaddr)

	if err != nil {
		return nil, Writer{}, err
	}

	sub, err := nc.QueueSubscribe(
		"worker.state",
		"go-workers",
		func(msg *nats.Msg) {
			var metadata model.Metadata

			if err := json.Unmarshal(msg.Data, &metadata); err != nil {
				fmt.Printf("ERROR UNABLE TO MARSHAL {%s}\n", err)
				return
			}

			channel <- metadata
		})

	if err != nil {
		return nil, Writer{}, err
	}

	return sub, Writer{nc}, nil
}
