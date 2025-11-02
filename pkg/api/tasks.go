package api

import (
	"net/http"
	"t1/pkg/db"
)

type TasksResponse struct {
	Tasks []*db.Task `json:"tasks"`
	Error string     `json:"error,omitempty"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	search := r.URL.Query().Get("search")
	limit := 50

	var tasks []*db.Task
	var err error

	if search != "" {
		tasks, err = db.SearchTasks(search, limit)
	} else {
		tasks, err = db.GetTasks(limit)
	}

	if err != nil {
		writeJSON(w, TasksResponse{Error: "Ошибка получения задач: " + err.Error()}, http.StatusInternalServerError)
		return
	}

	writeJSON(w, TasksResponse{Tasks: tasks}, http.StatusOK)
}
