package main

import (
	"database/sql"
	"log"
	"my_go_project/restApiService/internal/api"
	"my_go_project/restApiService/internal/repo"
	"net/http"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
)

func main() {
	// Подключение к БД
	//  docker run -d --name postgres-container `
	//  -e POSTGRES_USER=postgres `
	//  -e POSTGRES_PASSWORD=12345 `
	//  -e POSTGRES_DB=mydb `
	//  -p 5432:5432 `
	//  postgres:14
	connStr := "host=localhost port=5432 user=postgres password=12345 dbname=mydb sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Создаем репозиторий
	userRepo := repo.NewUserRepository(db)

	// Инициализируем с миграциями Goose
	migrationsDir := "C:\\Users\\user\\My_go_project\\restApiService\\migrations"
	if err := userRepo.Initialize(migrationsDir); err != nil {
		log.Fatal("Failed to initialize repository:", err)
	}

	//Закрываем соединение с БД по окончанию работы приложения
	defer userRepo.Close()

	// Устанавливаем репозиторий в API слой
	api.SetUserRepository(userRepo)
	log.Println("Application started successfully with Goose migrations")

	// Создаём роутер
	router := mux.NewRouter()

	// Регистрируем обработчики
	router.HandleFunc("/createUser", api.CreateUser).Methods("POST")
	log.Println("Сервер запущен на :8080")
	http.ListenAndServe(":8080", router)
}
