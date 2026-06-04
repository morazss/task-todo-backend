package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"task_todo/internal/database"
)

type taskListItem struct {
	ID          string   `json:"id"`
	ParentID    *string  `json:"parent_id"`
	Title       string   `json:"title"`
	Priority    string   `json:"priority"`
	Category    string   `json:"category"`     // legacy text
	CategoryID  *string  `json:"category_id"`  // normalized
	IsCompleted bool     `json:"is_completed"`
	IsPinned    bool     `json:"is_pinned"`
	IsDeleted   bool     `json:"is_deleted"`
	Deadline    *string  `json:"deadline"`
	CreatedAt   string   `json:"created_at"`
	UpdatedAt   string   `json:"updated_at"`

	// computed
	TotalSubtasks    int `json:"total_subtasks"`
	CompletedSubtasks int `json:"completed_subtasks"`
}

// TasksList provides sorted tasks with computed subtask progress, excluding soft-deleted
func TasksList(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	// Sorting rules:
	// 1) pinned and not completed first
	// 2) other active (not completed) next
	// 3) completed last
	// within active: overdue first, then priority (high>medium>low), then nearest deadline, then updated_at desc
	q := `
	SELECT 
	  t.id::text,
	  t.parent_id::text,
	  t.title,
	  t.priority,
	  t.category,
	  t.category_id::text,
	  t.is_completed,
	  t.is_pinned,
	  t.is_deleted,
	  to_char(t.deadline, 'YYYY-MM-DD"T"HH24:MI:SSZ'),
	  to_char(t.created_at, 'YYYY-MM-DD"T"HH24:MI:SSZ'),
	  to_char(t.updated_at, 'YYYY-MM-DD"T"HH24:MI:SSZ'),
	  -- computed counts
	  COALESCE((SELECT COUNT(1) FROM tasks s WHERE s.parent_id = t.id AND s.is_deleted = FALSE),0) AS total_subtasks,
	  COALESCE((SELECT COUNT(1) FROM tasks s WHERE s.parent_id = t.id AND s.is_deleted = FALSE AND s.is_completed = TRUE),0) AS completed_subtasks
	FROM tasks t
	WHERE t.is_deleted = FALSE
	ORDER BY 
	  CASE WHEN t.is_completed THEN 2 ELSE CASE WHEN t.is_pinned THEN 0 ELSE 1 END END,
	  -- overdue first within active groups
	  CASE WHEN t.is_completed THEN 0 ELSE CASE WHEN t.deadline IS NOT NULL AND t.deadline < NOW() THEN 0 ELSE 1 END END,
	  -- priority order: high(0),medium(1),low(2), others(3)
	  CASE LOWER(t.priority) WHEN 'high' THEN 0 WHEN 'medium' THEN 1 WHEN 'low' THEN 2 ELSE 3 END,
	  -- nearest deadline first, NULLS LAST
	  t.deadline NULLS LAST,
	  t.updated_at DESC
	`

	rows, err := database.DB.Query(ctx, q)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	items := make([]taskListItem, 0)
	for rows.Next() {
		var it taskListItem
		if err := rows.Scan(
			&it.ID, &it.ParentID, &it.Title, &it.Priority, &it.Category, &it.CategoryID,
			&it.IsCompleted, &it.IsPinned, &it.IsDeleted, &it.Deadline, &it.CreatedAt, &it.UpdatedAt,
			&it.TotalSubtasks, &it.CompletedSubtasks,
		); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		items = append(items, it)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}
