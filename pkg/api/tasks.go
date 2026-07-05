package api

import (
	"fmt"
	"net/http"

	"go_final_project/pkg/db"
)

const defaultTasksLimit = 50

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErrorStatus(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
		return
	}

	search := r.FormValue("search")

	tasks, err := db.Tasks(defaultTasksLimit, search)
	if err != nil {
		writeErrorStatus(w, http.StatusInternalServerError, err)
		return
	}

	writeJson(w, TasksResp{
		Tasks: tasks,
	})
}
