package main

import (
	"fmt"
	"log"
	"net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	// Проверяем, что это GET запрос
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}
	
	// Устанавливаем заголовок Content-Type
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	
	// Возвращаем "Привет мир"
	fmt.Fprint(w, "Привет мир")
}

func main() {
	// Регистрируем обработчик для корневого пути
	http.HandleFunc("/", helloHandler)
	
	// Запускаем сервер на порту 8080
	port := ":8080"
	fmt.Printf("Сервер запущен на порту %s\n", port)
	fmt.Println("Откройте http://localhost:8080 в браузере")
	
	log.Fatal(http.ListenAndServe(port, nil))
}


