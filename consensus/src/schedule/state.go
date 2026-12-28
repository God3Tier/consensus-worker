package schedule 

type State int 

const (
	Pending State = iota
	Waiting
	Completed 
	Failed
)