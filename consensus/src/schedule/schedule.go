package schedule

import (
	"consensus/src/yamlmodel"
	"slices"
	"strings"
)

type Schedule struct {
	Nodes map[string]*Node
}

func InitSchedule() Schedule {
	return Schedule{
		Nodes: make(map[string]*Node),
	}
}

func (s *Schedule) AddNode(task yamlmodel.JobTasks) error {
	if s.Nodes[task.TaskName] != nil {
		return TaskAlreadyExistError
	}

	dependecies := make([]*Node, 0, len(task.Dependencies))

	for _, dependency := range task.Dependencies {
		dependency := s.Nodes[dependency]
		if dependency == nil {
			return DependencyDoesntExistError
		}

		if dependency.IsDependent(task.TaskName) {
			return CircularDependencyError
		}
		dependecies = append(dependecies, dependency)
	}

	node := &Node{
		Name:         task.TaskName,
		Type:         task.Type,
		Config:       task.Config,
		State:        Pending,
		Dependencies: dependecies,
	}

	for _, dependency := range dependecies {
		dependency.Dependent = append(dependency.Dependent, node)
	}

	s.Nodes[task.TaskName] = node

	return nil
}

func (s *Schedule) ExecutableNodes(complete string) ([]*Node, error) {
	res := make([]*Node, 0, len(s.Nodes))

	if strings.EqualFold(complete, "") {
		for _, node := range s.Nodes {
			if len(node.Dependencies) == 0 {
				res = append(res, node)
			}
		}

		return res, nil
	}

	nodeCompleted := s.Nodes[complete]

	if nodeCompleted == nil {
		return nil, NodeDoesntExistError
	}

	for _, node := range nodeCompleted.Dependent {
		indx := slices.IndexFunc(node.Dependencies, func(node *Node) bool {
			return node.Name == complete
		})

		if indx == -1 {
			continue
		}

		node.Dependencies = slices.Delete(node.Dependencies, indx, indx+1)
		if len(node.Dependencies) == 0 {
			res = append(res, node)
		}
	}

	delete(s.Nodes, complete)

	if len(res) == 0 {
		return nil, nil
	}

	return res, nil
}

