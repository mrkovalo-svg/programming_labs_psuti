
package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

// Подготовка тестового API с отдельной базой данных.
func setupTestAPI(t *testing.T) *API {
	t.Helper()

	db, err := openDB(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	return &API{
		DB: db,
	}
}

// Выполнение тестового HTTP-запроса.
func request(api *API, method, path string, body interface{}) *httptest.ResponseRecorder {
	var buffer bytes.Buffer

	if body != nil {
		json.NewEncoder(&buffer).Encode(body)
	}

	req := httptest.NewRequest(method, path, &buffer)
	rec := httptest.NewRecorder()

	api.ServeHTTP(rec, req)

	return rec
}

// Тестирование создания пользователя.
func TestCreateUser(t *testing.T) {
	api := setupTestAPI(t)

	input := UserInput{
		Name:  "Иван",
		Age:   22,
		Email: "ivan@example.com",
	}

	rec := request(api, http.MethodPost, "/users", input)

	if rec.Code != http.StatusCreated {
		t.Fatalf("Ожидался статус 201, получен %d", rec.Code)
	}

	var user User

	if err := json.Unmarshal(rec.Body.Bytes(), &user); err != nil {
		t.Fatal(err)
	}

	if user.Name != input.Name || user.Age != input.Age {
		t.Fatal("Данные пользователя не совпадают")
	}

	if user.ID == 0 {
		t.Fatal("Идентификатор пользователя не создан")
	}
}

// Тестирование получения списка пользователей.
func TestGetUsers(t *testing.T) {
	api := setupTestAPI(t)

	request(api, http.MethodPost, "/users", UserInput{
		Name: "Иван", Age: 22, Email: "ivan@example.com",
	})

	rec := request(api, http.MethodGet, "/users", nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("Ожидался статус 200, получен %d", rec.Code)
	}

	var response UsersResponse

	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}

	if response.Total != 1 {
		t.Fatalf("Ожидался один пользователь, получено %d", response.Total)
	}
}

// Тестирование получения пользователя по ID.
func TestGetUserByID(t *testing.T) {
	api := setupTestAPI(t)

	request(api, http.MethodPost, "/users", UserInput{
		Name: "Иван", Age: 22, Email: "ivan@example.com",
	})

	rec := request(api, http.MethodGet, "/users/1", nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("Ожидался статус 200, получен %d", rec.Code)
	}

	var user User

	json.Unmarshal(rec.Body.Bytes(), &user)

	if user.ID != 1 {
		t.Fatal("Неверный идентификатор пользователя")
	}
}

// Тестирование обновления пользователя.
func TestUpdateUser(t *testing.T) {
	api := setupTestAPI(t)

	request(api, http.MethodPost, "/users", UserInput{
		Name: "Иван", Age: 22, Email: "ivan@example.com",
	})

	input := UserInput{
		Name:  "Пётр",
		Age:   25,
		Email: "petr@example.com",
	}

	rec := request(api, http.MethodPut, "/users/1", input)

	if rec.Code != http.StatusOK {
		t.Fatalf("Ожидался статус 200, получен %d", rec.Code)
	}

	var user User

	json.Unmarshal(rec.Body.Bytes(), &user)

	if user.Name != "Пётр" || user.Age != 25 {
		t.Fatal("Данные пользователя не обновились")
	}
}

// Тестирование удаления пользователя.
func TestDeleteUser(t *testing.T) {
	api := setupTestAPI(t)

	request(api, http.MethodPost, "/users", UserInput{
		Name: "Иван", Age: 22, Email: "ivan@example.com",
	})

	rec := request(api, http.MethodDelete, "/users/1", nil)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("Ожидался статус 204, получен %d", rec.Code)
	}

	rec = request(api, http.MethodGet, "/users/1", nil)

	if rec.Code != http.StatusNotFound {
		t.Fatal("Удалённый пользователь всё ещё существует")
	}
}

// Тестирование валидации данных.
func TestInvalidUser(t *testing.T) {
	api := setupTestAPI(t)

	input := UserInput{
		Name:  "I",
		Age:   200,
		Email: "invalid",
	}

	rec := request(api, http.MethodPost, "/users", input)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("Ожидался статус 400, получен %d", rec.Code)
	}
}

// Тестирование поиска пользователей по имени.
func TestFilterUsers(t *testing.T) {
	api := setupTestAPI(t)

	request(api, http.MethodPost, "/users", UserInput{
		Name: "Иван", Age: 22, Email: "ivan@example.com",
	})

	request(api, http.MethodPost, "/users", UserInput{
		Name: "Пётр", Age: 25, Email: "petr@example.com",
	})

	rec := request(api, http.MethodGet, "/users?name=Иван", nil)

	var response UsersResponse

	json.Unmarshal(rec.Body.Bytes(), &response)

	if response.Total != 1 {
		t.Fatalf("Ожидался один результат, получено %d", response.Total)
	}
}

// Тестирование пагинации.
func TestPagination(t *testing.T) {
	api := setupTestAPI(t)

	for i := 0; i < 5; i++ {
		request(api, http.MethodPost, "/users", UserInput{
			Name:  "Пользователь",
			Age:   20,
			Email: "user" + string(rune('0'+i)) + "@example.com",
		})
	}

	rec := request(api, http.MethodGet, "/users?page=1&limit=2", nil)

	var response UsersResponse

	json.Unmarshal(rec.Body.Bytes(), &response)

	if len(response.Data) != 2 {
		t.Fatalf("Ожидалось 2 пользователя, получено %d", len(response.Data))
	}

	if response.Total != 5 {
		t.Fatalf("Ожидалось всего 5 пользователей, получено %d", response.Total)
	}
}

// Тестирование отсутствующего маршрута.
func TestNotFound(t *testing.T) {
	api := setupTestAPI(t)

	rec := request(api, http.MethodGet, "/unknown", nil)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("Ожидался статус 404, получен %d", rec.Code)
	}
}

// Тестирование неподдерживаемого HTTP-метода.
func TestMethodNotAllowed(t *testing.T) {
	api := setupTestAPI(t)

	rec := request(api, http.MethodDelete, "/users", nil)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("Ожидался статус 405, получен %d", rec.Code)
	}
}