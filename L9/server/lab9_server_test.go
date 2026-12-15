package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	db, err := openDB(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	api := &API{DB: db, users: make(map[string]string), tokens: make(map[string]string)}
	s := httptest.NewServer(api)
	t.Cleanup(func() { s.Close(); db.Close() })
	return s
}

func callJSON(t *testing.T, method, url string, body interface{}, token string) (int, []byte) {
	t.Helper()
	var b bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&b).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req, err := http.NewRequest(method, url, &b)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out bytes.Buffer
	_, _ = out.ReadFrom(resp.Body)
	return resp.StatusCode, out.Bytes()
}

func authToken(t *testing.T, baseURL, username string) string {
	t.Helper()
	status, _ := callJSON(t, http.MethodPost, baseURL+"/register", Credentials{Username: username, Password: "pass1234"}, "")
	if status != http.StatusCreated {
		t.Fatalf("register status = %d", status)
	}
	status, data := callJSON(t, http.MethodPost, baseURL+"/login", Credentials{Username: username, Password: "pass1234"}, "")
	if status != http.StatusOK {
		t.Fatalf("login status = %d, body=%s", status, data)
	}
	var token TokenResponse
	if err := json.Unmarshal(data, &token); err != nil {
		t.Fatal(err)
	}
	if token.Token == "" {
		t.Fatal("empty token")
	}
	return token.Token
}

func TestAuthAndCRUDRoutes(t *testing.T) {
	s := newTestServer(t)
	token := authToken(t, s.URL, "tester")

	status, data := callJSON(t, http.MethodPost, s.URL+"/users", UserInput{Name: "Иван", Age: 25, Email: "ivan@example.com"}, token)
	if status != http.StatusCreated {
		t.Fatalf("POST /users: %d %s", status, data)
	}
	var created User
	if err := json.Unmarshal(data, &created); err != nil {
		t.Fatal(err)
	}
	if created.ID < 1 || created.Name != "Иван" {
		t.Fatalf("bad created user: %+v", created)
	}

	status, data = callJSON(t, http.MethodGet, fmt.Sprintf("%s/users/%d", s.URL, created.ID), nil, token)
	if status != http.StatusOK {
		t.Fatalf("GET /users/{id}: %d %s", status, data)
	}

	status, data = callJSON(t, http.MethodPut, fmt.Sprintf("%s/users/%d", s.URL, created.ID), UserInput{Name: "Пётр", Age: 30, Email: "petr@example.com"}, token)
	if status != http.StatusOK {
		t.Fatalf("PUT /users/{id}: %d %s", status, data)
	}
	var updated User
	if err := json.Unmarshal(data, &updated); err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Пётр" || updated.Age != 30 {
		t.Fatalf("bad updated user: %+v", updated)
	}

	status, data = callJSON(t, http.MethodGet, s.URL+"/users?page=1&limit=10", nil, token)
	if status != http.StatusOK {
		t.Fatalf("GET /users: %d %s", status, data)
	}
	var list UsersResponse
	if err := json.Unmarshal(data, &list); err != nil {
		t.Fatal(err)
	}
	if list.Total != 1 || len(list.Data) != 1 {
		t.Fatalf("bad list: %+v", list)
	}

	status, _ = callJSON(t, http.MethodDelete, fmt.Sprintf("%s/users/%d", s.URL, created.ID), nil, token)
	if status != http.StatusNoContent {
		t.Fatalf("DELETE /users/{id}: %d", status)
	}
	status, _ = callJSON(t, http.MethodGet, fmt.Sprintf("%s/users/%d", s.URL, created.ID), nil, token)
	if status != http.StatusNotFound {
		t.Fatalf("expected 404 after deletion, got %d", status)
	}
}

func TestAuthenticationErrors(t *testing.T) {
	s := newTestServer(t)
	for _, token := range []string{"", "not-a-token"} {
		status, _ := callJSON(t, http.MethodGet, s.URL+"/users", nil, token)
		if status != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", status)
		}
	}

	status, _ := callJSON(t, http.MethodPost, s.URL+"/register", Credentials{Username: "ab", Password: "123"}, "")
	if status != http.StatusBadRequest {
		t.Fatalf("expected invalid registration 400, got %d", status)
	}
	status, _ = callJSON(t, http.MethodPost, s.URL+"/register", Credentials{Username: "tester", Password: "pass1234"}, "")
	if status != http.StatusCreated {
		t.Fatalf("expected registration 201, got %d", status)
	}
	status, _ = callJSON(t, http.MethodPost, s.URL+"/register", Credentials{Username: "tester", Password: "pass1234"}, "")
	if status != http.StatusConflict {
		t.Fatalf("expected duplicate 409, got %d", status)
	}
	status, _ = callJSON(t, http.MethodPost, s.URL+"/login", Credentials{Username: "tester", Password: "wrong"}, "")
	if status != http.StatusUnauthorized {
		t.Fatalf("expected wrong password 401, got %d", status)
	}
}

func TestValidationFilteringAndPagination(t *testing.T) {
	s := newTestServer(t)
	token := authToken(t, s.URL, "tester")
	status, _ := callJSON(t, http.MethodPost, s.URL+"/users", UserInput{Name: "X", Age: 20, Email: "bad"}, token)
	if status != http.StatusBadRequest {
		t.Fatalf("expected validation 400, got %d", status)
	}

	for i := 0; i < 3; i++ {
		status, data := callJSON(t, http.MethodPost, s.URL+"/users", UserInput{
			Name: fmt.Sprintf("User%d", i), Age: 20 + i, Email: fmt.Sprintf("user%d@example.com", i),
		}, token)
		if status != http.StatusCreated {
			t.Fatalf("create: %d %s", status, data)
		}
	}
	status, data := callJSON(t, http.MethodGet, s.URL+"/users?min_age=21&max_age=22&page=1&limit=1", nil, token)
	if status != http.StatusOK {
		t.Fatalf("filtered GET: %d %s", status, data)
	}
	var list UsersResponse
	if err := json.Unmarshal(data, &list); err != nil {
		t.Fatal(err)
	}
	if list.Total != 2 || len(list.Data) != 1 || list.Data[0].Age != 21 {
		t.Fatalf("unexpected filtered page: %+v", list)
	}
	status, _ = callJSON(t, http.MethodGet, s.URL+"/users?page=0", nil, token)
	if status != http.StatusBadRequest {
		t.Fatalf("expected bad page 400, got %d", status)
	}
}

func TestSeveralClientsConcurrently(t *testing.T) {
	s := newTestServer(t)
	const count = 6
	tokens := make([]string, count)
	for i := range tokens {
		tokens[i] = authToken(t, s.URL, fmt.Sprintf("client%d", i))
	}

	var wg sync.WaitGroup
	errs := make(chan int, count)
	for i, token := range tokens {
		wg.Add(1)
		go func(i int, token string) {
			defer wg.Done()
			status, _ := callJSON(t, http.MethodPost, s.URL+"/users", UserInput{
				Name: fmt.Sprintf("Client%d", i), Age: 20 + i, Email: fmt.Sprintf("client%d@example.com", i),
			}, token)
			if status != http.StatusCreated {
				errs <- status
			}
		}(i, token)
	}
	wg.Wait()
	close(errs)
	for status := range errs {
		t.Errorf("concurrent request status = %d", status)
	}
}

func TestUnsupportedMethodAndUnknownRoute(t *testing.T) {
	s := newTestServer(t)
	token := authToken(t, s.URL, "tester")
	status, _ := callJSON(t, http.MethodPatch, s.URL+"/users", nil, token)
	if status != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", status)
	}
	status, _ = callJSON(t, http.MethodGet, s.URL+"/missing", nil, token)
	if status != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", status)
	}
}
