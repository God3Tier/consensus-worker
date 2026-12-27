package schedule

import "consensus/src/yamlmodel"


type Schedule struct {
	Nodes map[string]*Node
}

func Init_schedule() Schedule {
	return Schedule{
		Nodes: make(map[string]*Node), 
	}
}

func (s *Schedule) AddNode(task yamlmodel.JobTasks) error {
	if s.Nodes[task.TaskName] != nil {
		return TaskAlreadyExistError
	}

	dependents := make([]*Node, 0, len(task.Dependencies))

	for _, dependency := range task.Dependencies {
		dependency := s.Nodes[dependency]
		if dependency == nil {
			return DependencyDoesntExistError
		}

		if dependency.IsDependent(task.TaskName) {
			return CircularDependencyError
		}
		dependents = append(dependents, dependency)
	}

	node := &Node{
		Name:      task.TaskName,
		Type:      task.Type,
		Config:    task.Config,
		Dependent: dependents,
	}

	for _, dependency := range dependents {
		dependency.Dependencies = append(dependency.Dependencies, node)
	}
	

	s.Nodes[task.TaskName] = node

	return nil
}

func (s *Schedule) RemoveNode(name string) {
	delete(s.Nodes, name)
}
