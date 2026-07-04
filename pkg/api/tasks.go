package api

import (
	"fmt"
	"net/http"

	"go_final_project/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, fmt.Errorf("unsupported method"))
		return
	}

	search := r.FormValue("search")

	tasks, err := db.Tasks(50, search)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJson(w, TasksResp{
		Tasks: tasks,
	})
}
