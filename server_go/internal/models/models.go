package models

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
)

type CustomTime struct {
	time.Time
}

func (ct *CustomTime) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), "\"")
	if s == "null" || s == "" {
		ct.Time = time.Time{}
		return nil
	}

	formats := []string{
		time.RFC3339Nano,
		"2006-01-02T15:04:05.999999999Z07:00",
		"2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05.999999Z",
		"2006-01-02T15:04:05.999999",
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05.999999",
	}

	for _, f := range formats {
		t, err := time.Parse(f, s)
		if err == nil {
			ct.Time = t
			return nil
		}
	}
	
	var t time.Time
	if err := json.Unmarshal(b, &t); err == nil {
		ct.Time = t
		return nil
	}

	return nil
}

func (ct CustomTime) MarshalJSON() ([]byte, error) {
	if ct.Time.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(ct.Time.Format("2006-01-02T15:04:05.000Z"))
}

type Category struct {
	ID        uuid.UUID  `json:"id" db:"id"`
	Name      string     `json:"name" db:"name"`
	Color     string     `json:"color" db:"color"`
	IsDefault int        `json:"is_default" db:"is_default"` // ИЗМЕНЕНО на int, так как летит 0 или 1
	CreatedAt CustomTime `json:"created_at" db:"created_at"`
	UpdatedAt CustomTime `json:"updated_at" db:"updated_at"`
}

type Task struct {
	ID          uuid.UUID   `json:"id" db:"id"`
	ParentID    *uuid.UUID  `json:"parent_id" db:"parent_id"`
	Title       string      `json:"title" db:"title"`
	Priority    string      `json:"priority" db:"priority"`
	Category    string      `json:"category" db:"category"`
	CategoryID  *string     `json:"category_id" db:"category_id"`
	IsCompleted bool        `json:"is_completed" db:"is_completed"`
	IsPinned    bool        `json:"is_pinned" db:"is_pinned"`
	IsDeleted   bool        `json:"is_deleted" db:"is_deleted"`
	Deadline    *CustomTime `json:"deadline" db:"deadline"`
	CreatedAt   CustomTime  `json:"created_at" db:"created_at"`
	UpdatedAt   CustomTime  `json:"updated_at" db:"updated_at"`
}

type Attachment struct {
	ID         uuid.UUID  `json:"id" db:"id"`
	TaskID     uuid.UUID  `json:"task_id" db:"task_id"`
	FileName   string     `json:"file_name" db:"file_name"`
	FilePath   string     `json:"file_path" db:"file_path"`
	FileSize   int64      `json:"file_size" db:"file_size"`
	UploadedAt CustomTime `json:"uploaded_at" db:"uploaded_at"`
}

type SyncPayload struct {
	Tasks      []Task     `json:"tasks"`
	Categories []Category `json:"categories"`
}
