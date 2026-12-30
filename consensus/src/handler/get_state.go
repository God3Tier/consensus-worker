package handler

import (
	"consensus/src/schedule"
	"encoding/json"
	"fmt"
	"net/http"
)

type StateNodeResponse struct {
	Name         string   `json:"name"`
	Type         string   `json:"type"`
	Config       string   `json:"config"`
	Dependencies []string `json:"dependencies"`
}

func fromNode (node *schedule.Node) StateNodeResponse {
    dependencies := make([]string, 0, len(node.Dependencies))

    for _, node := range node.Dependencies {
        dependencies = append(dependencies, node.Name)
    }
    
	return StateNodeResponse{
	    Name: node.Name,
		Type: node.Type,
		Config: node.Type,
		Dependencies: dependencies,
	}
}

type StateResponse struct {
	Name      string              `json:"name"`
	Todo      []StateNodeResponse `json:"to_do"`
	Completed []string            `json:"completed"`
}

func ConvertFromSchedule(schedule *schedule.Schedule) StateResponse {
    nodes := make([]StateNodeResponse, len(schedule.Nodes))
    for _, node := range schedule.Nodes {
		nodes = append(nodes, fromNode(node))
	}

	return StateResponse{
	    Name: schedule.Name,
		Todo: nodes,
		Completed: schedule.Completed,
	}
}

func (h *Handler) GetState(w http.ResponseWriter, r *http.Request) {
    rawState := h.controller.GetState(); 

    state := make(map[int]StateResponse)

    for id, rs := range rawState {
        state[id] = ConvertFromSchedule(rs)
    }
    
	data, err := json.Marshal(state)
	if err != nil {
		http.Error(w, fmt.Sprintf("Unable to return state: {%s}", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(data)
	fmt.Printf("\nCURRENT STATE: %+v\n", state)
}
