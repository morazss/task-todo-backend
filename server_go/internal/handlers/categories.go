package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"task_todo/internal/database"
	"task_todo/internal/models"

	"github.com/google/uuid"
)

type categoryInput struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

// ensureDefaultCategory checks if default category exists, creates it if not.
func ensureDefaultCategory(ctx context.Context) (uuid.UUID, error) {
	var id uuid.UUID
	err := database.DB.QueryRow(ctx, `SELECT id FROM categories WHERE is_default = TRUE LIMIT 1`).Scan(&id)
	if err == nil {
		return id, nil
	}

	newID := uuid.New()
	_, err = database.DB.Exec(ctx, `INSERT INTO categories (id, name, color, is_default) VALUES ($1, 'Uncategorized', '#9e9e9e', TRUE)`, newID)
	if err != nil {
		return uuid.Nil, err
	}
	return newID, nil
}

// CategoriesList returns all categories, default first
func CategoriesList(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	rows, err := database.DB.Query(ctx, `SELECT id, name, color, is_default, created_at, updated_at FROM categories ORDER BY is_default DESC, name ASC`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var list []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Color, &c.IsDefault, &c.CreatedAt, &c.UpdatedAt); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		list = append(list, c)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}

// CategoriesCreate creates a new non-default category
func CategoriesCreate(w http.ResponseWriter, r *http.Request) {
	var in categoryInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}
	color := strings.TrimSpace(in.Color)
	if color == "" {
		color = "#9e9e9e"
	}

	ctx := context.Background()
	id := uuid.New()
	_, err := database.DB.Exec(ctx, `INSERT INTO categories (id, name, color, is_default) VALUES ($1,$2,$3,FALSE)`, id, name, color)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var c models.Category
	err = database.DB.QueryRow(ctx, `SELECT id, name, color, is_default, created_at, updated_at FROM categories WHERE id=$1`, id).Scan(&c.ID, &c.Name, &c.Color, &c.IsDefault, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(c)
}

// CategoriesUpdate updates category name/color. Default category cannot be renamed.
func CategoriesUpdate(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	cid, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	var in categoryInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}

	ctx := context.Background()
	var isDefault bool
	if err := database.DB.QueryRow(ctx, `SELECT is_default FROM categories WHERE id=$1`, cid).Scan(&isDefault); err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if isDefault {
		// allow color change but not name change
		if strings.TrimSpace(in.Name) != "" && !strings.EqualFold(strings.TrimSpace(in.Name), "Uncategorized") {
			http.Error(w, "default category cannot be renamed", http.StatusBadRequest)
			return
		}
	}

	name := strings.TrimSpace(in.Name)
	color := strings.TrimSpace(in.Color)
	if color == "" {
		color = "#9e9e9e"
	}
	if name == "" { // keep old name if empty
		_, err = database.DB.Exec(ctx, `UPDATE categories SET color=$1, updated_at=NOW() WHERE id=$2`, color, cid)
	} else {
		_, err = database.DB.Exec(ctx, `UPDATE categories SET name=$1, color=$2, updated_at=NOW() WHERE id=$3`, name, color, cid)
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var c models.Category
	if err := database.DB.QueryRow(ctx, `SELECT id, name, color, is_default, created_at, updated_at FROM categories WHERE id=$1`, cid).Scan(&c.ID, &c.Name, &c.Color, &c.IsDefault, &c.CreatedAt, &c.UpdatedAt); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c)
}

// CategoriesDelete deletes non-default category and reassigns tasks to default
func CategoriesDelete(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	cid, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	ctx := context.Background()
	var isDefault bool
	if err := database.DB.QueryRow(ctx, `SELECT is_default FROM categories WHERE id=$1`, cid).Scan(&isDefault); err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if isDefault {
		http.Error(w, "default category cannot be deleted", http.StatusBadRequest)
		return
	}

	defID, err := ensureDefaultCategory(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// reassign tasks
	if _, err := database.DB.Exec(ctx, `UPDATE tasks SET category_id=$1 WHERE category_id=$2`, defID, cid); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// delete
	if _, err := database.DB.Exec(ctx, `DELETE FROM categories WHERE id=$1`, cid); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
