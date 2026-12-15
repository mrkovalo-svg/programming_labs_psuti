package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Структуры совпадают с серверными.
type User struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

type UsersResponse struct {
	Data  []User `json:"data"`
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
	Total int    `json:"total"`
}

type UserInput struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

type Credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type TokenResponse struct {
	Token string `json:"token"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

// Клиент хранит адрес сервера и токен сессии.
type Client struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
}

// Отправка запроса. Токен передаётся в заголовке Authorization.
// Возвращает тело ответа; ошибки HTTP (код >= 400) превращаются в error.
func (c *Client) do(method, path string, body interface{}) ([]byte, error) {
	if c.HTTP == nil {
		c.HTTP = &http.Client{Timeout: 10 * time.Second}
	}
	var reader io.Reader

	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, c.BaseURL+path, reader)
	if err != nil {
		return nil, err
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("сервер недоступен: %v", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		var e ErrorResponse
		message := strings.TrimSpace(string(data))

		if json.Unmarshal(data, &e) == nil && e.Error != "" {
			message = e.Error
		}

		if resp.StatusCode == http.StatusUnauthorized && c.Token != "" {
			c.Token = ""
			message += " (токен недействителен, войдите заново)"
		}

		return nil, fmt.Errorf("ошибка %d: %s", resp.StatusCode, message)
	}

	return data, nil
}

// Регистрация.
func (c *Client) Register(username, password string) error {
	_, err := c.do("POST", "/register", Credentials{username, password})
	return err
}

// Вход: сохраняем токен сессии.
func (c *Client) Login(username, password string) error {
	data, err := c.do("POST", "/login", Credentials{username, password})
	if err != nil {
		return err
	}

	var t TokenResponse
	if err := json.Unmarshal(data, &t); err != nil {
		return err
	}

	c.Token = t.Token
	return nil
}

// Список пользователей. query - строка вида "name=Иван&page=1".
func (c *Client) List(query string) (*UsersResponse, error) {
	path := "/users"
	if query != "" {
		path += "?" + query
	}

	data, err := c.do("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var r UsersResponse
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, err
	}

	return &r, nil
}

// Получение одного пользователя.
func (c *Client) Get(id int64) (*User, error) {
	data, err := c.do("GET", fmt.Sprintf("/users/%d", id), nil)
	if err != nil {
		return nil, err
	}

	var u User
	if err := json.Unmarshal(data, &u); err != nil {
		return nil, err
	}

	return &u, nil
}

// Создание пользователя.
func (c *Client) Create(name string, age int, email string) (*User, error) {
	data, err := c.do("POST", "/users", UserInput{Name: name, Age: age, Email: email})
	if err != nil {
		return nil, err
	}

	var u User
	if err := json.Unmarshal(data, &u); err != nil {
		return nil, err
	}

	return &u, nil
}

// Обновление пользователя.
func (c *Client) Update(id int64, name string, age int, email string) (*User, error) {
	data, err := c.do("PUT", fmt.Sprintf("/users/%d", id), UserInput{Name: name, Age: age, Email: email})
	if err != nil {
		return nil, err
	}

	var u User
	if err := json.Unmarshal(data, &u); err != nil {
		return nil, err
	}

	return &u, nil
}

// Удаление пользователя.
func (c *Client) Delete(id int64) error {
	_, err := c.do("DELETE", fmt.Sprintf("/users/%d", id), nil)
	return err
}

// ---------- Вывод ----------

func printUser(u *User) {
	fmt.Printf("ID: %d\nИмя: %s\nВозраст: %d\nEmail: %s\n", u.ID, u.Name, u.Age, u.Email)
}

func printUsers(r *UsersResponse) {
	if len(r.Data) == 0 {
		fmt.Println("Пользователи не найдены.")
		return
	}

	fmt.Printf("%-5s %-20s %-8s %s\n", "ID", "Имя", "Возраст", "Email")
	fmt.Println(strings.Repeat("-", 55))

	for _, u := range r.Data {
		fmt.Printf("%-5d %-20s %-8d %s\n", u.ID, u.Name, u.Age, u.Email)
	}

	fmt.Printf("Страница %d, на странице до %d, всего найдено: %d\n", r.Page, r.Limit, r.Total)
}

// ---------- Ввод ----------

var input = bufio.NewReader(os.Stdin)

// Чтение строки. При конце ввода (Ctrl+D) программа завершается.
func ask(prompt string) string {
	fmt.Print(prompt)

	line, err := input.ReadString('\n')
	if err != nil && line == "" {
		fmt.Println()
		os.Exit(0)
	}

	return strings.TrimSpace(line)
}

func askInt(prompt string) (int, bool) {
	n, err := strconv.Atoi(ask(prompt))
	if err != nil {
		fmt.Println("Ошибка: нужно ввести число.")
		return 0, false
	}

	return n, true
}

// Ввод полей пользователя (для создания и обновления).
func askUserFields() (string, int, string, bool) {
	name := ask("Имя: ")

	age, ok := askInt("Возраст: ")
	if !ok {
		return "", 0, "", false
	}

	email := ask("Email: ")

	return name, age, email, true
}

func showError(err error) {
	fmt.Println("!", err)
}

func printMenu(c *Client) {
	status := "не авторизован"
	if c.Token != "" {
		status = "авторизован"
	}

	fmt.Printf("\n=== Меню (%s) ===\n", status)
	fmt.Println("1. Регистрация")
	fmt.Println("2. Вход")
	fmt.Println("3. Список пользователей")
	fmt.Println("4. Найти пользователя по ID")
	fmt.Println("5. Добавить пользователя")
	fmt.Println("6. Обновить пользователя")
	fmt.Println("7. Удалить пользователя")
	fmt.Println("0. Выход")
}

func main() {
	server := flag.String("server", "http://localhost:8080", "адрес сервера")
	flag.Parse()

	c := &Client{
		BaseURL: strings.TrimRight(*server, "/"),
		HTTP:    &http.Client{Timeout: 10 * time.Second},
	}

	for {
		printMenu(c)

		switch ask("Выбор: ") {
		case "1":
			username := ask("Логин: ")
			password := ask("Пароль: ")

			if err := c.Register(username, password); err != nil {
				showError(err)
			} else {
				fmt.Println("Аккаунт создан. Теперь войдите (пункт 2).")
			}

		case "2":
			username := ask("Логин: ")
			password := ask("Пароль: ")

			if err := c.Login(username, password); err != nil {
				showError(err)
			} else {
				fmt.Println("Вход выполнен, токен сохранён.")
			}

		case "3":
			// Необязательные фильтры: пустой ввод пропускает параметр.
			q := url.Values{}

			if v := ask("Имя содержит (Enter - пропустить): "); v != "" {
				q.Set("name", v)
			}
			if v := ask("Мин. возраст (Enter - пропустить): "); v != "" {
				q.Set("min_age", v)
			}
			if v := ask("Макс. возраст (Enter - пропустить): "); v != "" {
				q.Set("max_age", v)
			}
			if v := ask("Страница (Enter - 1): "); v != "" {
				q.Set("page", v)
			}
			if v := ask("Размер страницы (Enter - 10): "); v != "" {
				q.Set("limit", v)
			}

			r, err := c.List(q.Encode())
			if err != nil {
				showError(err)
			} else {
				printUsers(r)
			}

		case "4":
			id, ok := askInt("ID: ")
			if !ok {
				continue
			}

			u, err := c.Get(int64(id))
			if err != nil {
				showError(err)
			} else {
				printUser(u)
			}

		case "5":
			name, age, email, ok := askUserFields()
			if !ok {
				continue
			}

			u, err := c.Create(name, age, email)
			if err != nil {
				showError(err)
			} else {
				fmt.Println("Пользователь создан:")
				printUser(u)
			}

		case "6":
			id, ok := askInt("ID: ")
			if !ok {
				continue
			}

			name, age, email, ok := askUserFields()
			if !ok {
				continue
			}

			u, err := c.Update(int64(id), name, age, email)
			if err != nil {
				showError(err)
			} else {
				fmt.Println("Пользователь обновлён:")
				printUser(u)
			}

		case "7":
			id, ok := askInt("ID: ")
			if !ok {
				continue
			}

			if err := c.Delete(int64(id)); err != nil {
				showError(err)
			} else {
				fmt.Println("Пользователь удалён.")
			}

		case "0":
			fmt.Println("Пока!")
			return

		default:
			fmt.Println("Неизвестный пункт меню.")
		}
	}
}
