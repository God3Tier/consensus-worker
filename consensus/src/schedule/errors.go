package schedule

type ScheduleError string

const (
	NodeDoesntExistError       ScheduleError = "Completed node not found"
	TaskAlreadyExistError      ScheduleError = "Task already exist"
	DependencyDoesntExistError ScheduleError = "Dependency doesnt exist"
	CircularDependencyError    ScheduleError = "Circular Dependency"
)

func (s ScheduleError) Error() string {
	return string(s)
}
