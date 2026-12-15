package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClientLoginStoresTokenAndSendsBearerHeader(t *testing.T) {
	var sawAuth string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/login":
			var credentials Credentials
			if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil {
				t.Error(err)
			}
			if credentials.Username != "tester" {
				t.Errorf("unexpected credentials: %+v", credentials)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"token":"test-token"}`))
		case "/users":
			sawAuth = r.Header.Get("Authorization")
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":[],"page":1,"limit":10,"total":0}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer s.Close()

	c := &Client{BaseURL: s.URL, HTTP: s.Client()}
	if err := c.Login("tester", "password"); err != nil {
		t.Fatal(err)
	}
	if c.Token != "test-token" {
		t.Fatalf("token not saved: %q", c.Token)
	}
	if _, err := c.List(""); err != nil {
		t.Fatal(err)
	}
	if sawAuth != "Bearer test-token" {
		t.Fatalf("Authorization header = %q", sawAuth)
	}
}

func TestClientCRUDRequestBodies(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer token" {
			t.Errorf("missing bearer token")
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/users",
			r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/users/"):
			var input UserInput
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
				t.Error(err)
			}
			if input.Name != "Test" || input.Age != 22 || input.Email != "test@example.com" {
				t.Errorf("unexpected input: %+v", input)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprint(w, `{"id":7,"name":"Test","age":22,"email":"test@example.com"}`)
		case r.Method == http.MethodGet && r.URL.Path == "/users/7":
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprint(w, `{"id":7,"name":"Test","age":22,"email":"test@example.com"}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/users/7":
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	defer s.Close()

	c := &Client{BaseURL: s.URL, Token: "token", HTTP: s.Client()}
	if _, err := c.Create("Test", 22, "test@example.com"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Get(7); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Update(7, "Test", 22, "test@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := c.Delete(7); err != nil {
		t.Fatal(err)
	}
}

func TestClientHandlesHTTPErrorAndClearsInvalidToken(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = fmt.Fprint(w, `{"error":"требуется авторизация"}`)
	}))
	defer s.Close()

	c := &Client{BaseURL: s.URL, Token: "expired", HTTP: s.Client()}
	if _, err := c.List(""); err == nil {
		t.Fatal("expected HTTP error")
	}
	if c.Token != "" {
		t.Fatal("invalid token was not cleared")
	}
}
