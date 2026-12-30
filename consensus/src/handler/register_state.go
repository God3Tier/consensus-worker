package handler

import (
	"consensus/src/model"
	"fmt"
	"net/http"

	"gopkg.in/yaml.v3"
)

func (h *Handler) RegisterSchedule(w http.ResponseWriter, r *http.Request) {
	var scheduleRequest model.YamlFile

	if err := yaml.NewDecoder(r.Body).Decode(&scheduleRequest); err != nil {
		http.Error(w, "Invalid Yaml", http.StatusBadRequest)
		return
	}

	channel, id, err := h.controller.AddSchedule(scheduleRequest)

	if err != nil {
		http.Error(w, fmt.Sprintf("Unable to add schedule: {%s}", err), http.StatusInternalServerError)
		return
	}

	// TODO: This can overwhelm the server if not careful due to uncontrolled spawning (as of now)
	//       Need to develop a thread worker thing to ensure that it doesnt crash the program
	go func(channel chan string, id int) {
		h.controller.CheckForCompletion(channel, id)
	}(channel, id)

	w.WriteHeader(http.StatusAccepted)
}
