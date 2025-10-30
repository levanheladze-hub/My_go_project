package api

import (
	"encoding/json"
	"io"
	"log"
	"my_go_project/restApiService/internal/repo"
	"my_go_project/restApiService/models"
	"net/http"
)

// Добавляем глобальную переменную для репозитория
var userRepo *repo.UserRepository

// SetUserRepository устанавливает репозиторий (вызывается из main)
func SetUserRepository(repo *repo.UserRepository) {
	userRepo = repo
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	// Проверяем Content-Type
	if r.Header.Get("Content-Type") != "application/json" {
		http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
		return
	}

	// Читаем тело запроса
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Unable to read request body", http.StatusBadRequest)
		return
	}

	// Проверяем что JSON не пустой
	if len(body) == 0 {
		http.Error(w, "Request body is empty", http.StatusBadRequest)
		return
	}

	// Парсим JSON в структуру UserRequest
	var userReq models.UserRequest
	if err := json.Unmarshal(body, &userReq); err != nil {
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	} else {
		log.Printf("Получен новый пользователь: Email='%s', FirstName='%s', LastName='%s', Age=%d",
			userReq.Email, userReq.FirstName, userReq.LastName, userReq.Age)
	}

	// Валидация данных UserRequest
	if err := userReq.Validate(); err != nil {
		http.Error(w, "Validation error: "+err.Error(), http.StatusBadRequest)
		return
	} else {
		log.Println("Validation success")
	}

	// Вызываем метод репозитория
	err = userRepo.CreateUser(&userReq)
	if err != nil {
		http.Error(w, "Failed to create user: "+err.Error(), http.StatusInternalServerError)
		return
	} else {
		log.Println("Create user success")
	}

	// Отправляем ответ клиенту
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Пользователь создан",
		"user":    userReq,
	})
}
