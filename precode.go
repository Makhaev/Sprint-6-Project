package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// Task ...
type Task struct {
	ID           string   `json:"id"`
	Description  string   `json:"description"`
	Note         string   `json:"note"`
	Applications []string `json:"applications"`
}

var tasks = map[string]Task{
	"1": {
		ID:          "1",
		Description: "Сделать финальное задание темы REST API",
		Note:        "Если сегодня сделаю, то завтра будет свободный день. Ура!",
		Applications: []string{
			"VS Code",
			"Terminal",
			"git",
		},
	},
	"2": {
		ID:          "2",
		Description: "Протестировать финальное задание с помощью Postmen",
		Note:        "Лучше это делать в процессе разработки, каждый раз, когда запускаешь сервер и проверяешь хендлер",
		Applications: []string{
			"VS Code",
			"Terminal",
			"git",
			"Postman",
		},
	},
}

// Ниже напишите обработчики для каждого эндпоинта

// Обработчик для получения всех задач
func handleGetAllTasks(res http.ResponseWriter, req *http.Request) {
	var allTasks []Task
	for _, value := range tasks {
		allTasks = append(allTasks, value)
	}

	res.Header().Set("Content-Type", "application/json")
	res.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(res).Encode(allTasks); err != nil {
		http.Error(res, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}
}

// обработчик для отправки задачи на сервер
func handleCreateTask(res http.ResponseWriter, req *http.Request) {
	defer req.Body.Close()

	var newTask Task

	res.Header().Set("Content-Type", "application/json")
	if err := json.NewDecoder(req.Body).Decode(&newTask); err != nil {
		http.Error(res, `{"error":"Invalid JSON"}`, http.StatusBadRequest)
		return
	}

	if newTask.ID == "" {
		http.Error(res, `{"error":"Task ID is required"}`, http.StatusBadRequest)
		return
	}

	tasks[newTask.ID] = newTask
	res.WriteHeader(http.StatusCreated)
}

// Обработчик для получения задачи по ID

func handleGetTaskByID(res http.ResponseWriter, req *http.Request) {
	id := chi.URLParam(req, "id")

	task, ok := tasks[id]
	if !ok {
		http.Error(res, "ID not found", http.StatusBadRequest)
		return
	}

	resp, err := json.Marshal(task)
	if err != nil {
		http.Error(res, err.Error(), http.StatusBadRequest)
		return
	}

	res.Header().Set("Content-Type", "application/json")
	res.WriteHeader(http.StatusOK)
	res.Write(resp)

}

// Обработчик удаления задачи по ID

func handleDeleteTask(res http.ResponseWriter, req *http.Request) {
	id := chi.URLParam(req, "id")
	res.Header().Set("Content-Type", "application/json")
	_, ok := tasks[id]
	if !ok {
		http.Error(res, "ID not found", http.StatusBadRequest)
		return
	}

	delete(tasks, id)
	res.WriteHeader(http.StatusOK)
	res.Write([]byte(`{"message":"Task deleted successfully"}`))
}

func main() {
	r := chi.NewRouter()

	// здесь регистрируйте ваши обработчики
	r.Get("/tasks", handleGetAllTasks)
	r.Post("/tasks", handleCreateTask)
	r.Get("/tasks/{id}", handleGetTaskByID)
	r.Delete("/tasks/{id}", handleDeleteTask)
	if err := http.ListenAndServe(":8080", r); err != nil {
		fmt.Printf("Ошибка при запуске сервера: %s", err.Error())
		return
	}
}
