package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"sync"

	_ "modernc.org/sqlite"
)

// Структура пользователя.
type User struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

// Данные, получаемые при создании или обновлении пользователя.
type UserInput struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

// Структура ответа при получении списка пользователей.
type UsersResponse struct {
	Data  []User `json:"data"`
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
	Total int    `json:"total"`
}

// Структура ошибки API.
type ErrorResponse struct {
	Error string `json:"error"`
}

// Структура API.
type API struct {
	DB     *sql.DB
	mu     sync.RWMutex
	users  map[string]string
	tokens map[string]string
}

// Создание подключения к базе данных.
func openDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	// Ограничиваем количество одновременных подключений.
	db.SetMaxOpenConns(1)

	// Проверяем подключение.
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	// Создаём таблицу пользователей.
	query := `
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			age INTEGER NOT NULL,
			email TEXT NOT NULL
		);
	`

	if _, err := db.Exec(query); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

// Отправка JSON-ответа.
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Ошибка отправки JSON: %v", err)
	}
}

// Централизованная обработка ошибок.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, ErrorResponse{
		Error: message,
	})
}

// Проверка входных данных пользователя.
func validateUser(input *UserInput) error {
	input.Name = strings.TrimSpace(input.Name)
	input.Email = strings.TrimSpace(input.Email)

	if len(input.Name) < 2 || len(input.Name) > 100 {
		return errors.New("имя должно содержать от 2 до 100 символов")
	}

	if input.Age < 0 || input.Age > 150 {
		return errors.New("возраст должен находиться в диапазоне от 0 до 150")
	}

	if len(input.Email) > 254 {
		return errors.New("слишком длинный адрес электронной почты")
	}

	email, err := mail.ParseAddress(input.Email)
	if err != nil || email.Address != input.Email {
		return errors.New("некорректный адрес электронной почты")
	}

	return nil
}

// Чтение и проверка JSON из запроса.
func decodeJSON(r *http.Request, dst interface{}) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return err
	}

	var extra interface{}

	if err := decoder.Decode(&extra); err != io.EOF {
		return errors.New("запрос должен содержать один JSON-объект")
	}

	return nil
}

// Получение пользователя по идентификатору.
func (api *API) getUser(id int64) (User, error) {
	var user User

	query := `
		SELECT id, name, age, email
		FROM users
		WHERE id = ?
	`

	err := api.DB.QueryRow(query, id).Scan(
		&user.ID,
		&user.Name,
		&user.Age,
		&user.Email,
	)

	return user, err
}

// Обработчик GET /users.
func (api *API) getUsers(w http.ResponseWriter, r *http.Request) {
	// Получаем параметры пагинации.
	page := 1
	limit := 10

	if value := r.URL.Query().Get("page"); value != "" {
		n, err := strconv.Atoi(value)
		if err != nil || n < 1 {
			writeError(w, http.StatusBadRequest, "некорректный номер страницы")
			return
		}
		page = n
	}

	if value := r.URL.Query().Get("limit"); value != "" {
		n, err := strconv.Atoi(value)
		if err != nil || n < 1 || n > 100 {
			writeError(w, http.StatusBadRequest, "limit должен находиться от 1 до 100")
			return
		}
		limit = n
	}

	// Получаем параметры фильтрации.
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	ageValue := r.URL.Query().Get("age")
	minAgeValue := r.URL.Query().Get("min_age")
	maxAgeValue := r.URL.Query().Get("max_age")

	conditions := []string{}
	args := []interface{}{}

	if name != "" {
		conditions = append(conditions, "name LIKE ?")
		args = append(args, "%"+name+"%")
	}

	if ageValue != "" {
		age, err := strconv.Atoi(ageValue)
		if err != nil || age < 0 || age > 150 {
			writeError(w, http.StatusBadRequest, "некорректный возраст")
			return
		}

		conditions = append(conditions, "age = ?")
		args = append(args, age)
	}

	if minAgeValue != "" {
		age, err := strconv.Atoi(minAgeValue)
		if err != nil || age < 0 || age > 150 {
			writeError(w, http.StatusBadRequest, "некорректный минимальный возраст")
			return
		}

		conditions = append(conditions, "age >= ?")
		args = append(args, age)
	}

	if maxAgeValue != "" {
		age, err := strconv.Atoi(maxAgeValue)
		if err != nil || age < 0 || age > 150 {
			writeError(w, http.StatusBadRequest, "некорректный максимальный возраст")
			return
		}

		conditions = append(conditions, "age <= ?")
		args = append(args, age)
	}

	if minAgeValue != "" && maxAgeValue != "" {
		minAge, _ := strconv.Atoi(minAgeValue)
		maxAge, _ := strconv.Atoi(maxAgeValue)

		if minAge > maxAge {
			writeError(w, http.StatusBadRequest, "min_age не может быть больше max_age")
			return
		}
	}

	// Формируем условие SQL-запроса.
	where := ""

	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}

	// Получаем общее количество найденных пользователей.
	var total int

	countQuery := "SELECT COUNT(*) FROM users" + where

	err := api.DB.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка получения пользователей")
		return
	}

	// Получаем пользователей с учётом пагинации.
	query := `
		SELECT id, name, age, email
		FROM users
	` + where + `
		ORDER BY id
		LIMIT ? OFFSET ?
	`

	queryArgs := append([]interface{}{}, args...)
	queryArgs = append(queryArgs, limit, (page-1)*limit)

	rows, err := api.DB.Query(query, queryArgs...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка выполнения запроса")
		return
	}
	defer rows.Close()

	users := []User{}

	for rows.Next() {
		var user User

		if err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Age,
			&user.Email,
		); err != nil {
			writeError(w, http.StatusInternalServerError, "ошибка чтения данных")
			return
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка чтения данных")
		return
	}

	writeJSON(w, http.StatusOK, UsersResponse{
		Data:  users,
		Page:  page,
		Limit: limit,
		Total: total,
	})
}

// Обработчик GET /users/{id}.
func (api *API) getUserByID(w http.ResponseWriter, r *http.Request, id int64) {
	user, err := api.getUser(id)

	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "пользователь не найден")
		return
	}

	if err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка получения пользователя")
		return
	}

	writeJSON(w, http.StatusOK, user)
}

// Обработчик POST /users.
func (api *API) createUser(w http.ResponseWriter, r *http.Request) {
	var input UserInput

	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON")
		return
	}

	if err := validateUser(&input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	query := `
		INSERT INTO users (name, age, email)
		VALUES (?, ?, ?)
	`

	result, err := api.DB.Exec(query, input.Name, input.Age, input.Email)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка создания пользователя")
		return
	}

	id, err := result.LastInsertId()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка получения идентификатора")
		return
	}

	user, err := api.getUser(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка получения созданного пользователя")
		return
	}

	w.Header().Set("Location", fmt.Sprintf("/users/%d", id))
	writeJSON(w, http.StatusCreated, user)
}

// Обработчик PUT /users/{id}.
func (api *API) updateUser(w http.ResponseWriter, r *http.Request, id int64) {
	var input UserInput

	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON")
		return
	}

	if err := validateUser(&input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	query := `
		UPDATE users
		SET name = ?, age = ?, email = ?
		WHERE id = ?
	`

	_, err := api.DB.Exec(query, input.Name, input.Age, input.Email, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка обновления пользователя")
		return
	}

	user, err := api.getUser(id)

	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "пользователь не найден")
		return
	}

	if err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка получения пользователя")
		return
	}

	writeJSON(w, http.StatusOK, user)
}

// Обработчик DELETE /users/{id}.
func (api *API) deleteUser(w http.ResponseWriter, r *http.Request, id int64) {
	result, err := api.DB.Exec(
		"DELETE FROM users WHERE id = ?",
		id,
	)

	if err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка удаления пользователя")
		return
	}

	affected, err := result.RowsAffected()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ошибка получения результата удаления")
		return
	}

	if affected == 0 {
		writeError(w, http.StatusNotFound, "пользователь не найден")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Данные для регистрации и входа.
type Credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type TokenResponse struct {
	Token string `json:"token"`
}

// Создание случайного токена сессии.
func newToken() (string, error) {
	data := make([]byte, 32)
	if _, err := rand.Read(data); err != nil {
		return "", err
	}
	return hex.EncodeToString(data), nil
}

// Регистрация пользователя. Учётные записи хранятся в памяти сервера.
func (api *API) register(w http.ResponseWriter, r *http.Request) {
	var credentials Credentials
	if err := decodeJSON(r, &credentials); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON")
		return
	}
	credentials.Username = strings.TrimSpace(credentials.Username)
	if len(credentials.Username) < 3 || len(credentials.Username) > 50 ||
		len(credentials.Password) < 4 || len(credentials.Password) > 100 {
		writeError(w, http.StatusBadRequest, "логин должен содержать 3–50 символов, пароль — 4–100 символов")
		return
	}

	api.mu.Lock()
	defer api.mu.Unlock()
	if api.users == nil {
		api.users = make(map[string]string)
	}
	if _, exists := api.users[credentials.Username]; exists {
		writeError(w, http.StatusConflict, "пользователь с таким логином уже существует")
		return
	}
	api.users[credentials.Username] = credentials.Password
	writeJSON(w, http.StatusCreated, map[string]string{"message": "аккаунт создан"})
}

// Вход и выдача токена сессии.
func (api *API) login(w http.ResponseWriter, r *http.Request) {
	var credentials Credentials
	if err := decodeJSON(r, &credentials); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON")
		return
	}

	api.mu.RLock()
	password, exists := api.users[strings.TrimSpace(credentials.Username)]
	api.mu.RUnlock()
	if !exists || password != credentials.Password {
		writeError(w, http.StatusUnauthorized, "неверный логин или пароль")
		return
	}

	token, err := newToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось создать токен")
		return
	}
	api.mu.Lock()
	if api.tokens == nil {
		api.tokens = make(map[string]string)
	}
	api.tokens[token] = strings.TrimSpace(credentials.Username)
	api.mu.Unlock()

	writeJSON(w, http.StatusOK, TokenResponse{Token: token})
}

// Проверка Bearer-токена. Это простая авторизация для лабораторной №9,
// без JWT, ролей и криптографической защиты из лабораторной №10.
func (api *API) authorized(r *http.Request) bool {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if !strings.HasPrefix(header, "Bearer ") {
		return false
	}
	token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	if token == "" {
		return false
	}
	api.mu.RLock()
	defer api.mu.RUnlock()
	_, exists := api.tokens[token]
	return exists
}

// Главный обработчик HTTP-запросов.
func (api *API) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(r.URL.Path, "/")

	if path == "register" && r.Method == http.MethodPost {
		api.register(w, r)
		return
	}
	if path == "login" && r.Method == http.MethodPost {
		api.login(w, r)
		return
	}
	if path == "register" || path == "login" {
		w.Header().Set("Allow", "POST")
		writeError(w, http.StatusMethodNotAllowed, "метод не поддерживается")
		return
	}

	if strings.HasPrefix(path, "users") && !api.authorized(r) {
		writeError(w, http.StatusUnauthorized, "требуется авторизация")
		return
	}

	// Маршруты для коллекции пользователей.
	if path == "users" {
		switch r.Method {
		case http.MethodGet:
			api.getUsers(w, r)

		case http.MethodPost:
			api.createUser(w, r)

		default:
			w.Header().Set("Allow", "GET, POST")
			writeError(w, http.StatusMethodNotAllowed, "метод не поддерживается")
		}

		return
	}

	// Маршруты для конкретного пользователя.
	if strings.HasPrefix(path, "users/") {
		idPath := strings.TrimPrefix(path, "users/")

		if idPath == "" || strings.Contains(idPath, "/") {
			writeError(w, http.StatusNotFound, "маршрут не найден")
			return
		}

		id, err := strconv.ParseInt(idPath, 10, 64)
		if err != nil || id < 1 {
			writeError(w, http.StatusBadRequest, "некорректный идентификатор")
			return
		}

		switch r.Method {
		case http.MethodGet:
			api.getUserByID(w, r, id)

		case http.MethodPut:
			api.updateUser(w, r, id)

		case http.MethodDelete:
			api.deleteUser(w, r, id)

		default:
			w.Header().Set("Allow", "GET, PUT, DELETE")
			writeError(w, http.StatusMethodNotAllowed, "метод не поддерживается")
		}

		return
	}

	writeError(w, http.StatusNotFound, "маршрут не найден")
}

// Точка входа программы.
func main() {
	db, err := openDB("users.db")
	if err != nil {
		log.Fatal("Ошибка подключения к базе данных:", err)
	}
	defer db.Close()

	api := &API{
		DB:     db,
		users:  make(map[string]string),
		tokens: make(map[string]string),
	}

	server := &http.Server{
		Addr:    ":8080",
		Handler: api,
	}

	log.Println("REST API запущен на http://localhost:8080")

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
