package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHelloHandler(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		expectedStatus int
		expectedBody   string
		expectedHeader string
	}{
		{
			name:           "GET запрос должен возвращать 200 OK",
			method:         http.MethodGet,
			expectedStatus: http.StatusOK,
			expectedBody:   "Привет мир",
			expectedHeader: "text/plain; charset=utf-8",
		},
		{
			name:           "POST запрос должен возвращать 405 Method Not Allowed",
			method:         http.MethodPost,
			expectedStatus: http.StatusMethodNotAllowed,
			expectedBody:   "Метод не разрешен\n",
			expectedHeader: "",
		},
		{
			name:           "PUT запрос должен возвращать 405 Method Not Allowed",
			method:         http.MethodPut,
			expectedStatus: http.StatusMethodNotAllowed,
			expectedBody:   "Метод не разрешен\n",
			expectedHeader: "",
		},
		{
			name:           "DELETE запрос должен возвращать 405 Method Not Allowed",
			method:         http.MethodDelete,
			expectedStatus: http.StatusMethodNotAllowed,
			expectedBody:   "Метод не разрешен\n",
			expectedHeader: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Создаем тестовый запрос
			req := httptest.NewRequest(tt.method, "/", nil)

			// Создаем ResponseRecorder для записи ответа
			w := httptest.NewRecorder()

			// Вызываем обработчик
			helloHandler(w, req)

			// Проверяем статус код
			if w.Code != tt.expectedStatus {
				t.Errorf("Ожидался статус %d, получен %d", tt.expectedStatus, w.Code)
			}

			// Проверяем тело ответа
			if w.Body.String() != tt.expectedBody {
				t.Errorf("Ожидалось тело %q, получено %q", tt.expectedBody, w.Body.String())
			}

			// Проверяем заголовок Content-Type для успешных запросов
			if tt.method == http.MethodGet {
				contentType := w.Header().Get("Content-Type")
				if contentType != tt.expectedHeader {
					t.Errorf("Ожидался заголовок Content-Type %q, получен %q", tt.expectedHeader, contentType)
				}
			}
		})
	}
}

func TestHelloHandler_EdgeCases(t *testing.T) {
	t.Run("Запрос с пустым методом", func(t *testing.T) {
		req := httptest.NewRequest("", "/", nil)
		w := httptest.NewRecorder()

		helloHandler(w, req)

		// Пустой метод по умолчанию обрабатывается как GET
		if w.Code != http.StatusOK {
			t.Errorf("Ожидался статус %d, получен %d", http.StatusOK, w.Code)
		}
	})

	t.Run("Запрос с нестандартным методом", func(t *testing.T) {
		req := httptest.NewRequest("CUSTOM", "/", nil)
		w := httptest.NewRecorder()

		helloHandler(w, req)

		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("Ожидался статус %d, получен %d", http.StatusMethodNotAllowed, w.Code)
		}
	})
}

// Интеграционный тест для проверки работы сервера
func TestServerIntegration(t *testing.T) {
	// Создаем тестовый сервер
	server := httptest.NewServer(http.HandlerFunc(helloHandler))
	defer server.Close()

	t.Run("GET запрос к серверу", func(t *testing.T) {
		resp, err := http.Get(server.URL)
		if err != nil {
			t.Fatalf("Ошибка при выполнении запроса: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Ожидался статус %d, получен %d", http.StatusOK, resp.StatusCode)
		}

		// Проверяем заголовок Content-Type
		contentType := resp.Header.Get("Content-Type")
		expectedContentType := "text/plain; charset=utf-8"
		if contentType != expectedContentType {
			t.Errorf("Ожидался заголовок Content-Type %q, получен %q", expectedContentType, contentType)
		}
	})

	t.Run("POST запрос к серверу", func(t *testing.T) {
		resp, err := http.Post(server.URL, "application/json", nil)
		if err != nil {
			t.Fatalf("Ошибка при выполнении запроса: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusMethodNotAllowed {
			t.Errorf("Ожидался статус %d, получен %d", http.StatusMethodNotAllowed, resp.StatusCode)
		}
	})
}

// Бенчмарк тест для проверки производительности
func BenchmarkHelloHandler(b *testing.B) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		helloHandler(w, req)
	}
}
