package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"task_todo/internal/database"
	"task_todo/internal/models"

	"github.com/google/uuid"
)

// HandleFileUpload — финализированная версия
// Требует multipart/form-data с полями: file (binary) и task_id (UUID). Сохраняет файл и пишет метаданные в attachments.
func HandleFileUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Ограничим размер запроса (например, до 32 МБ)
	r.Body = http.MaxBytesReader(w, r.Body, 32<<20)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		http.Error(w, "failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	taskIDStr := r.FormValue("task_id")
	if taskIDStr == "" {
		http.Error(w, "task_id is required", http.StatusBadRequest)
		return
	}
	taskID, err := uuid.Parse(taskIDStr)
	if err != nil {
		http.Error(w, "invalid task_id", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file not provided: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	if err := os.MkdirAll("./uploads", os.ModePerm); err != nil {
		http.Error(w, "failed to ensure uploads dir: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// уникальное имя файла во избежание коллизий
	fileID := uuid.New()
	filename := fmt.Sprintf("%s_%s", fileID.String(), header.Filename)
	dstPath := filepath.Join("./uploads", filename)
	dst, err := os.Create(dstPath)
	if err != nil {
		http.Error(w, "failed to create file: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	written, err := io.Copy(dst, file)
	if err != nil {
		http.Error(w, "failed to save file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Сохраняем метаданные
	now := time.Now()
	attID := fileID
	_, err = database.DB.Exec(r.Context(),
		`INSERT INTO attachments (id, task_id, file_name, file_path, file_size, uploaded_at)
		 VALUES ($1,$2,$3,$4,$5,$6)`,
		attID, taskID, header.Filename, dstPath, written, now,
	)
	if err != nil {
		http.Error(w, "failed to insert metadata: "+err.Error(), http.StatusInternalServerError)
		return
	}

	resp := models.Attachment{
		ID:         attID,
		TaskID:     taskID,
		FileName:   header.Filename,
		FilePath:   dstPath,
		FileSize:   written,
		UploadedAt: models.CustomTime{Time: now},
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// HandleFileDownload — выдача файла по id из таблицы attachments
func HandleFileDownload(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	attID, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var att models.Attachment
	var uploadedAt time.Time
	err = database.DB.QueryRow(r.Context(), `SELECT id, task_id, file_name, file_path, file_size, uploaded_at FROM attachments WHERE id=$1`, attID).
		Scan(&att.ID, &att.TaskID, &att.FileName, &att.FilePath, &att.FileSize, &uploadedAt)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	att.UploadedAt = models.CustomTime{Time: uploadedAt}

	f, err := os.Open(att.FilePath)
	if err != nil {
		http.Error(w, "file not accessible", http.StatusInternalServerError)
		return
	}
	defer f.Close()

	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", att.FileName))
	http.ServeContent(w, r, att.FileName, att.UploadedAt.Time, f)
}

// TaskAttachments — список вложений по задаче
func TaskAttachments(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	tid, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	rows, err := database.DB.Query(r.Context(), `SELECT id, task_id, file_name, file_path, file_size, uploaded_at FROM attachments WHERE task_id=$1 ORDER BY uploaded_at DESC`, tid)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var list []models.Attachment
	for rows.Next() {
		var a models.Attachment
		var uploadedAt time.Time
		if err := rows.Scan(&a.ID, &a.TaskID, &a.FileName, &a.FilePath, &a.FileSize, &uploadedAt); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		a.UploadedAt = models.CustomTime{Time: uploadedAt}
		list = append(list, a)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}
