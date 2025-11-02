package api

import (
	"net/http"
	"t1/pkg/db"
	"time"
)

// taskDoneHandler обработчик для отметки задачи как выполненной
func taskDoneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSONError(w, "Не указан идентификатор задачи", http.StatusBadRequest)
		return
	}

	// Получаем задачу из базы данных
	task, err := db.GetTask(id)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Если задача не повторяется - удаляем ее
	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			writeJSONError(w, err.Error(), http.StatusBadRequest)
			return
		}
	} else {
		// Если задача повторяется - вычисляем следующую дату
		now := time.Now()
		nextDate, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			writeJSONError(w, "Ошибка вычисления следующей даты: "+err.Error(), http.StatusBadRequest)
			return
		}

		// Обновляем дату задачи
		if err := db.UpdateDate(id, nextDate); err != nil {
			writeJSONError(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	// Возвращаем пустой JSON при успехе
	writeJSON(w, struct{}{}, http.StatusOK)
}
