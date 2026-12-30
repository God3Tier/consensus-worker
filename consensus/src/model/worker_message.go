package model

type MessageWorker struct {
	ScheduleID int               `json:"schedule_id"`
	Name       string            `json:"name"`
	Type       string            `json:"type"`
	Config     map[string]string `json:"config"`
}
