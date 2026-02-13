package api

import (
	"log"
	"net/http"

	"bd/pkg/db"
)

const TaskLimit = 50

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		return
	}

	tasks, err := db.Tasks(TaskLimit)
	if err != nil {
		log.Printf("tasksHandler: db.Tasks error: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if tasks == nil {
		tasks = []*db.Task{}
	}

	log.Printf("tasksHandler: returning %d tasks", len(tasks))

	writeJSON(w, http.StatusOK, TasksResp{Tasks: tasks})
}
