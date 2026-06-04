package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"task_todo/internal/database"
	"task_todo/internal/models"
)

func HandleSync(w http.ResponseWriter, r *http.Request) {
	var payload models.SyncPayload

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		log.Printf("JSON Decode Error: %v", err)
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	ctx := context.Background()

	// 1. Синхронизация КАТЕГОРИЙ
	for _, c := range payload.Categories {
		var dbUpdatedAt time.Time
		err := database.DB.QueryRow(ctx, "SELECT updated_at FROM categories WHERE id = $1", c.ID).Scan(&dbUpdatedAt)
		
		isDef := c.IsDefault != 0

		if err != nil {
			_, _ = database.DB.Exec(ctx,
				`INSERT INTO categories (id, name, color, is_default, created_at, updated_at) 
				 VALUES ($1, $2, $3, $4, $5, $6)`,
				c.ID, c.Name, c.Color, isDef, c.CreatedAt.Time, c.UpdatedAt.Time,
			)
		} else if c.UpdatedAt.Time.After(dbUpdatedAt) {
			_, _ = database.DB.Exec(ctx,
				`UPDATE categories SET name=$1, color=$2, is_default=$3, updated_at=$4 WHERE id=$5`,
				c.Name, c.Color, isDef, c.UpdatedAt.Time, c.ID,
			)
		}
	}

	// 2. Синхронизация ЗАДАЧ
	for _, task := range payload.Tasks {
		var cleanCategoryID *uuid.UUID
		if task.CategoryID != nil {
			if parsedID, err := uuid.Parse(*task.CategoryID); err == nil {
				cleanCategoryID = &parsedID
			}
		}

		var cleanParentID *uuid.UUID
		if task.ParentID != nil {
			var exists bool
			database.DB.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM tasks WHERE id = $1)", task.ParentID).Scan(&exists)
			if exists {
				cleanParentID = task.ParentID
			}
		}

		var dbUpdatedAt time.Time
		err := database.DB.QueryRow(ctx, "SELECT updated_at FROM tasks WHERE id = $1", task.ID).Scan(&dbUpdatedAt)

		if err != nil {
			_, _ = database.DB.Exec(ctx,
				`INSERT INTO tasks (id, parent_id, title, priority, category, category_id, is_completed, is_pinned, is_deleted, deadline, created_at, updated_at) 
				 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
				task.ID, cleanParentID, task.Title, task.Priority, task.Category, cleanCategoryID, task.IsCompleted, task.IsPinned, task.IsDeleted, task.Deadline, task.CreatedAt.Time, task.UpdatedAt.Time,
			)
		} else if task.UpdatedAt.Time.After(dbUpdatedAt) {
			_, _ = database.DB.Exec(ctx,
				`UPDATE tasks SET parent_id=$1, title=$2, priority=$3, category=$4, category_id=$5, is_completed=$6, is_pinned=$7, is_deleted=$8, deadline=$9, updated_at=$10 
				 WHERE id=$11`,
				cleanParentID, task.Title, task.Priority, task.Category, cleanCategoryID, task.IsCompleted, task.IsPinned, task.IsDeleted, task.Deadline, task.UpdatedAt.Time, task.ID,
			)
		}
	}

	// 3. Сбор актуальных КАТЕГОРИЙ для ответа
	allCategories := []models.Category{} // Инициализация пустым срезом, чтобы в JSON было []
	catRows, err := database.DB.Query(ctx, "SELECT id, name, color, is_default, created_at, updated_at FROM categories")
	if err == nil {
		defer catRows.Close()
		for catRows.Next() {
			var c models.Category
			var ca, ua time.Time
			var isDef bool
			if err := catRows.Scan(&c.ID, &c.Name, &c.Color, &isDef, &ca, &ua); err == nil {
				c.CreatedAt = models.CustomTime{Time: ca}
				c.UpdatedAt = models.CustomTime{Time: ua}
				if isDef { c.IsDefault = 1 } else { c.IsDefault = 0 }
				allCategories = append(allCategories, c)
			}
		}
	}

	// 4. Сбор актуальных ЗАДАЧ для ответа
	allTasks := []models.Task{} // Инициализация пустым срезом
	taskRows, err := database.DB.Query(ctx, "SELECT id, parent_id, title, priority, category, category_id, is_completed, is_pinned, is_deleted, deadline, created_at, updated_at FROM tasks")
	if err == nil {
		defer taskRows.Close()
		for taskRows.Next() {
			var t models.Task
			var ca, ua time.Time
			var dbCategoryID *uuid.UUID
			if err := taskRows.Scan(&t.ID, &t.ParentID, &t.Title, &t.Priority, &t.Category, &dbCategoryID, &t.IsCompleted, &t.IsPinned, &t.IsDeleted, &t.Deadline, &ca, &ua); err == nil {
				if dbCategoryID != nil {
					s := dbCategoryID.String()
					t.CategoryID = &s
				}
				t.CreatedAt = models.CustomTime{Time: ca}
				t.UpdatedAt = models.CustomTime{Time: ua}
				allTasks = append(allTasks, t)
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.SyncPayload{
		Tasks:      allTasks,
		Categories: allCategories,
	})
}
