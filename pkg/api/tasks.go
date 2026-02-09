package api

import (
	"log"
	"net/http"

	"bd/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.Tasks(50)
	if err != nil {
		log.Printf("tasksHandler: db.Tasks error: %v", err)
		_ = writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	if tasks == nil {
		tasks = []*db.Task{}
	}

	log.Printf("tasksHandler: returning %d tasks", len(tasks))
	_ = writeJSON(w, TasksResp{Tasks: tasks})
}
