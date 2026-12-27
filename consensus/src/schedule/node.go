package schedule

import (
	"strings"
)

type Node struct {
	Name         string
	Type         string
	Config       map[string]string
	Dependencies []*Node
	Dependent    []*Node
}

func (n *Node) IsDependent(other string) bool {
	for _, dependency := range n.Dependencies {
		if strings.EqualFold(dependency.Name, other) {
			return true
		}
	}

	return false
}
