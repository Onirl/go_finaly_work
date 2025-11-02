package db

import (
	"database/sql"
	"fmt"
	"strconv"
)

// Task структура задачи
type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

// AddTask добавляет задачу в базу данных
func AddTask(task *Task) (int64, error) {
	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`

	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return id, nil
}

// GetTask возвращает задачу по ID
func GetTask(id string) (*Task, error) {
	// Конвертируем ID из строки в int64 для поиска в БД
	taskID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("неверный идентификатор задачи")
	}

	query := `SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`

	var dbID int64
	task := &Task{}

	err = DB.QueryRow(query, taskID).Scan(&dbID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("задача не найдена")
		}
		return nil, err
	}

	task.ID = strconv.FormatInt(dbID, 10)
	return task, nil
}

// UpdateTask обновляет задачу
func UpdateTask(task *Task) error {
	// Конвертируем ID из строки в int64
	taskID, err := strconv.ParseInt(task.ID, 10, 64)
	if err != nil {
		return fmt.Errorf("неверный идентификатор задачи")
	}

	query := `UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`

	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, taskID)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if count == 0 {
		return fmt.Errorf("задача не найдена")
	}

	return nil
}

// UpdateDate обновляет только дату задачи
func UpdateDate(id string, newDate string) error {
	// Конвертируем ID из строки в int64
	taskID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("неверный идентификатор задачи")
	}

	query := `UPDATE scheduler SET date = ? WHERE id = ?`

	res, err := DB.Exec(query, newDate, taskID)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if count == 0 {
		return fmt.Errorf("задача не найдена")
	}

	return nil
}

// DeleteTask удаляет задачу по ID
func DeleteTask(id string) error {
	// Конвертируем ID из строки в int64
	taskID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("неверный идентификатор задачи")
	}

	query := `DELETE FROM scheduler WHERE id = ?`

	res, err := DB.Exec(query, taskID)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if count == 0 {
		return fmt.Errorf("задача не найдена")
	}

	return nil
}

// GetTasks возвращает список задач с ограничением по количеству
func GetTasks(limit int) ([]*Task, error) {
	query := `SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date LIMIT ?`

	rows, err := DB.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		var id int64
		task := &Task{}
		err := rows.Scan(&id, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, err
		}
		task.ID = strconv.FormatInt(id, 10)
		tasks = append(tasks, task)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	if tasks == nil {
		tasks = make([]*Task, 0)
	}

	return tasks, nil
}

// SearchTasks возвращает задачи по поисковому запросу
func SearchTasks(search string, limit int) ([]*Task, error) {
	// Проверяем, является ли поисковый запрос датой в формате DD.MM.YYYY
	if isDateSearch(search) {
		date, err := convertSearchDate(search)
		if err != nil {
			return nil, err
		}
		return searchTasksByDate(date, limit)
	}

	// Обычный поиск по тексту
	return searchTasksByText(search, limit)
}

// isDateSearch проверяет, является ли поисковый запрос датой в формате DD.MM.YYYY
func isDateSearch(search string) bool {
	if len(search) != 10 {
		return false
	}
	if search[2] != '.' || search[5] != '.' {
		return false
	}
	return true
}

// convertSearchDate конвертирует дату из формата DD.MM.YYYY в YYYYMMDD
func convertSearchDate(search string) (string, error) {
	day := search[0:2]
	month := search[3:5]
	year := search[6:10]
	return year + month + day, nil
}

// searchTasksByDate ищет задачи по конкретной дате
func searchTasksByDate(date string, limit int) ([]*Task, error) {
	query := `SELECT id, date, title, comment, repeat FROM scheduler WHERE date = ? ORDER BY date LIMIT ?`

	rows, err := DB.Query(query, date, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		var id int64
		task := &Task{}
		err := rows.Scan(&id, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, err
		}
		task.ID = strconv.FormatInt(id, 10)
		tasks = append(tasks, task)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	if tasks == nil {
		tasks = make([]*Task, 0)
	}

	return tasks, nil
}

// searchTasksByText ищет задачи по тексту в заголовке или комментарии
func searchTasksByText(search string, limit int) ([]*Task, error) {
	searchPattern := "%" + search + "%"
	query := `SELECT id, date, title, comment, repeat FROM scheduler 
	          WHERE title LIKE ? OR comment LIKE ? 
	          ORDER BY date LIMIT ?`

	rows, err := DB.Query(query, searchPattern, searchPattern, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		var id int64
		task := &Task{}
		err := rows.Scan(&id, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, err
		}
		task.ID = strconv.FormatInt(id, 10)
		tasks = append(tasks, task)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	if tasks == nil {
		tasks = make([]*Task, 0)
	}

	return tasks, nil
}
