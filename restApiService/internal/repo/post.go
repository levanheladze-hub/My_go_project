package repo

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	model "my_go_project/restApiService/models"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
)

type UserRepository struct {
	db *sql.DB
}

// NewUserRepository создает новый репозиторий
func NewUserRepository(db *sql.DB) *UserRepository {
	log.Println("Создано новое соединение с БД")
	return &UserRepository{db: db}
}

// Initialize проверяет подключение и запускает миграции Goose
func (r *UserRepository) Initialize(migrationsDir string) error {
	// Проверяем подключение к БД
	if err := r.db.Ping(); err != nil {
		return fmt.Errorf("database connection failed: %w", err)
	}

	// Устанавливаем dialect для Goose
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("failed to set dialect: %w", err)
	}

	// Запускаем миграции Goose
	if err := goose.Up(r.db, migrationsDir); err != nil {
		return fmt.Errorf("goose migrations failed: %w", err)
	}

	log.Println("Database migrations applied successfully")
	return nil
}

// Close закрывает подключение к БД
func (r *UserRepository) Close() error {
	if r.db != nil {
		return r.db.Close()
	}
	return nil
}

// CheckEmailUnique проверяет уникальность email
func (r *UserRepository) CheckEmailUnique(email string) (bool, error) {
	// Проверяем подключение к БД
	if err := r.db.Ping(); err != nil {
		return false, fmt.Errorf("database connection failed: %w", err)
	}

	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`
	err := r.db.QueryRow(query, email).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("database error checking email: %w", err)
	} else {
		log.Println("email уникален")
	}
	return !exists, nil // возвращаем true если email уникален
}

// CheckUUIDUnique проверяет уникальность UUID
func (r *UserRepository) CheckUUIDUnique(id uuid.UUID) (bool, error) {
	// Проверяем подключение к БД
	if err := r.db.Ping(); err != nil {
		return false, fmt.Errorf("database connection failed: %w", err)
	}

	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`
	err := r.db.QueryRow(query, id).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("database error checking UUID: %w", err)
	}
	return !exists, nil // возвращаем true если UUID уникален
}

// GenerateUniqueUUID генерирует уникальный UUID
func (r *UserRepository) GenerateUniqueUUID() (uuid.UUID, error) {
	const maxAttempts = 10 // ограничиваем количество попыток

	for i := 0; i < maxAttempts; i++ {
		userID := uuid.New()

		isUnique, err := r.CheckUUIDUnique(userID)
		if err != nil {
			return uuid.Nil, fmt.Errorf("failed to check UUID uniqueness: %w", err)
		}

		if isUnique {
			return userID, nil
		}
	}

	return uuid.Nil, errors.New("failed to generate unique UUID after multiple attempts")
}

// SaveUserToDB сохраняет пользователя в БД
func (r *UserRepository) SaveUserToDB(user *model.User) error {
	// Проверяем подключение к БД
	if err := r.db.Ping(); err != nil {
		return fmt.Errorf("database connection failed: %w", err)
	}

	query := `
        INSERT INTO users (id, email, first_name, last_name, age, is_active, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
    `

	_, err := r.db.Exec(
		query,
		user.ID,
		user.Email,
		user.FirstName,
		user.LastName,
		user.Age,
		user.IsActive,
		user.CreatedAt,
		user.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to insert user into database: %w", err)
	} else {
		log.Println("Объект занесён в БД")
	}
	return nil
}

// CreateUser создает нового пользователя в БД
func (r *UserRepository) CreateUser(apiUser *model.UserRequest) error {
	// Проверяем уникальность email
	isEmailUnique, err := r.CheckEmailUnique(apiUser.Email)
	if err != nil {
		return fmt.Errorf("failed to check email uniqueness: %w", err)
	}

	if !isEmailUnique {
		return errors.New("user with this email already exists")
	}

	// Генерируем уникальный UUID
	userID, err := r.GenerateUniqueUUID()
	if err != nil {
		return fmt.Errorf("failed to generate user ID: %w", err)
	}

	// Создаем структуру для БД
	repoUser := &model.User{
		ID:        userID,
		Email:     apiUser.Email,
		FirstName: apiUser.FirstName,
		LastName:  apiUser.LastName,
		Age:       apiUser.Age,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Сохраняем пользователя в БД
	return r.SaveUserToDB(repoUser)
}

////GetUserByEmail получает пользователя по email
//func (r *UserRepository) GetUserByEmail(email string) (*repoModel.User, error) {
//	// Проверяем подключение к БД
//	if err := r.db.Ping(); err != nil {
//		return nil, fmt.Errorf("database connection failed: %w", err)
//	}
//
//	var user repoModel.User
//	query := `SELECT id, email, first_name, last_name, age, is_active, created_at, updated_at
//	          FROM users WHERE email = $1`
//
//	err := r.db.QueryRow(query, email).Scan(
//		&user.ID, &user.Email, &user.FirstName, &user.LastName,
//		&user.Age, &user.IsActive, &user.CreatedAt, &user.UpdatedAt,
//	)
//
//	if err != nil {
//		if err == sql.ErrNoRows {
//			return nil, errors.New("user not found")
//		}
//		return nil, fmt.Errorf("database error: %w", err)
//	}
//
//	return &user, nil
//}
//
//// GetUserByID получает пользователя по ID
//func (r *UserRepository) GetUserByID(id uuid.UUID) (*repoModel.User, error) {
//	// Проверяем подключение к БД
//	if err := r.db.Ping(); err != nil {
//		return nil, fmt.Errorf("database connection failed: %w", err)
//	}
//
//	var user repoModel.User
//	query := `SELECT id, email, first_name, last_name, age, is_active, created_at, updated_at
//	          FROM users WHERE id = $1`
//
//	err := r.db.QueryRow(query, id).Scan(
//		&user.ID, &user.Email, &user.FirstName, &user.LastName,
//		&user.Age, &user.IsActive, &user.CreatedAt, &user.UpdatedAt,
//	)
//
//	if err != nil {
//		if err == sql.ErrNoRows {
//			return nil, errors.New("user not found")
//		}
//		return nil, fmt.Errorf("database error: %w", err)
//	}
//
//	return &user, nil
//}
