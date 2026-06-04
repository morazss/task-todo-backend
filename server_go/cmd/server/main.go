package main

import (
	"log"
	"net/http"
	"os"

	"task_todo/internal/database"
	"task_todo/internal/handlers"
)

// Middleware для CORS
func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

		if r.Method == "OPTIONS" {
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	// Инициализируем БД
	database.ConnectDB()
	defer database.DB.Close()

	// Прогоняем миграции схемы
	if err := database.Migrate(); err != nil {
		log.Fatalf("Ошибка миграции БД: %v", err)
	}

	// Создаем папку для файлов, если её нет
	if err := os.MkdirAll("./uploads", os.ModePerm); err != nil {
		log.Fatalf("Ошибка создания папки uploads: %v", err)
	}

	mux := http.NewServeMux()

	// Эндпоинты
	// Синхронизация
	mux.HandleFunc("POST /sync", handlers.HandleSync)

	// Категории
	mux.HandleFunc("GET /api/categories", handlers.CategoriesList)
	mux.HandleFunc("POST /api/categories", handlers.CategoriesCreate)
	mux.HandleFunc("PUT /api/categories/{id}", handlers.CategoriesUpdate)
	mux.HandleFunc("DELETE /api/categories/{id}", handlers.CategoriesDelete)

	// Задачи
	mux.HandleFunc("GET /api/tasks", handlers.TasksList)

	// Файлы
	mux.HandleFunc("POST /api/upload", handlers.HandleFileUpload)
	mux.HandleFunc("GET /api/download/{id}", handlers.HandleFileDownload)
	mux.HandleFunc("GET /api/tasks/{id}/attachments", handlers.TaskAttachments)

	// Оборачиваем mux в CORS middleware
	handler := enableCORS(mux)

	log.Println("Сервер запущен на порту :8080...")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatalf("Ошибка запуска сервера: %v", err)
	}
}
