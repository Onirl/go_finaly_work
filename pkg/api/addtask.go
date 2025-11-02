package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"t1/pkg/db"
	"time"
)

type AddTaskRequest struct {
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

type AddTaskResponse struct {
	ID    string `json:"id,omitempty"`
	Error string `json:"error,omitempty"`
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	var req AddTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, AddTaskResponse{Error: fmt.Sprintf("Ошибка декодирования JSON: %v", err)}, http.StatusBadRequest)
		return
	}

	if req.Title == "" {
		writeJSON(w, AddTaskResponse{Error: "Не указан заголовок задачи"}, http.StatusBadRequest)
		return
	}

	task := &db.Task{
		Date:    req.Date,
		Title:   req.Title,
		Comment: req.Comment,
		Repeat:  req.Repeat,
	}

	if err := validateAndProcessTaskDate(task); err != nil {
		writeJSON(w, AddTaskResponse{Error: err.Error()}, http.StatusBadRequest)
		return
	}

	id, err := db.AddTask(task)
	if err != nil {
		writeJSON(w, AddTaskResponse{Error: fmt.Sprintf("Ошибка базы данных: %v", err)}, http.StatusInternalServerError)
		return
	}

	writeJSON(w, AddTaskResponse{ID: strconv.FormatInt(id, 10)}, http.StatusOK)
}

func validateAndProcessTaskDate(task *db.Task) error {
	now := time.Now()
	if task.Date == "" {
		task.Date = now.Format(dateFormat)
		return nil
	}

	if err := validateDateStrict(task.Date); err != nil {
		return err
	}
	date, err := time.Parse(dateFormat, task.Date)
	if err != nil {
		return fmt.Errorf("неверный формат даты: %s", task.Date)
	}
	if task.Repeat != "" {
		_, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return fmt.Errorf("неверное правило повторения: %v", err)
		}
	}
	if isAfter(now, date) {
		if task.Repeat == "" {
			task.Date = now.Format(dateFormat)
		} else {
			nextDate, err := NextDate(now, task.Date, task.Repeat)
			if err != nil {
				return fmt.Errorf("неверное правило повторения: %v", err)
			}
			task.Date = nextDate
		}
	}

	return nil
}

func validateDateStrict(dateStr string) error {
	if len(dateStr) != 8 {
		return fmt.Errorf("неверный формат даты: %s", dateStr)
	}
	for _, char := range dateStr {
		if char < '0' || char > '9' {
			return fmt.Errorf("неверный формат даты: %s", dateStr)
		}
	}
	year, err := strconv.Atoi(dateStr[0:4])
	if err != nil {
		return fmt.Errorf("неверный формат даты: %s", dateStr)
	}

	month, err := strconv.Atoi(dateStr[4:6])
	if err != nil || month < 1 || month > 12 {
		return fmt.Errorf("неверный формат даты: %s", dateStr)
	}

	day, err := strconv.Atoi(dateStr[6:8])
	if err != nil {
		return fmt.Errorf("неверный формат даты: %s", dateStr)
	}

	daysInMonth := daysInMonth(year, month)
	if day < 1 || day > daysInMonth {
		return fmt.Errorf("неверный формат даты: %s", dateStr)
	}

	return nil
}
