package controllers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"backend/db"

	"github.com/google/uuid"
)

const maxFileSize = 5 << 20
const maxPhotos   = 6
const uploadDir = "./static/uploads"

var allowedMIME = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

type Photo struct {
	ID         int    `json:"id"`
	URL        string `json:"url"`
	IsPrimary  bool   `json:"is_primary"`
	OrderIndex int    `json:"order_index"`
}

func GetPhotosHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	rows, err := db.DB.Query(
		`SELECT id, url, is_primary, order_index FROM photos
		 WHERE user_id = $1 ORDER BY order_index ASC`, userID)
	if err != nil {
		http.Error(w, "DB error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	photos := []Photo{}
	for rows.Next() {
		var p Photo
		rows.Scan(&p.ID, &p.URL, &p.IsPrimary, &p.OrderIndex)
		photos = append(photos, p)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(photos)
}

func UploadPhotoHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var count int
	db.DB.QueryRow(`SELECT COUNT(*) FROM photos WHERE user_id = $1`, userID).Scan(&count)
	if count >= maxPhotos {
		http.Error(w, "Maximum 6 photos allowed", http.StatusBadRequest)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxFileSize)
	if err := r.ParseMultipartForm(maxFileSize); err != nil {
		http.Error(w, "File too large (max 5MB)", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("photo")
	if err != nil {
		http.Error(w, "Invalid file field", http.StatusBadRequest)
		return
	}
	defer file.Close()

	buf := make([]byte, 512)
	file.Read(buf)
	mimeType := http.DetectContentType(buf)
	file.Seek(0, 0)

	if !allowedMIME[mimeType] {
		http.Error(w, "Only JPEG, PNG, WebP allowed", http.StatusBadRequest)
		return
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	filename := uuid.New().String() + ext
	dir := filepath.Join(uploadDir, strconv.Itoa(userID))
	os.MkdirAll(dir, 0755)

	dst, err := os.Create(filepath.Join(dir, filename))
	if err != nil {
		http.Error(w, "Could not save file", http.StatusInternalServerError)
		return
	}
	defer dst.Close()
	io.Copy(dst, file)

	url := fmt.Sprintf("/static/uploads/%d/%s", userID, filename)
	isPrimary := count == 0

	var photo Photo
	db.DB.QueryRow(`
		INSERT INTO photos (user_id, url, filename, is_primary, order_index)
		VALUES ($1, $2, $3, $4,
			(SELECT COALESCE(MAX(order_index)+1, 0) FROM photos WHERE user_id=$1))
		RETURNING id, url, is_primary, order_index`,
		userID, url, filename, isPrimary,
	).Scan(&photo.ID, &photo.URL, &photo.IsPrimary, &photo.OrderIndex)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(photo)
}

func DeletePhotoHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	photoID := r.PathValue("id")

	var filename string
	err := db.DB.QueryRow(
		`DELETE FROM photos WHERE id=$1 AND user_id=$2 RETURNING filename`,
		photoID, userID,
	).Scan(&filename)

	if err == sql.ErrNoRows {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	os.Remove(filepath.Join(uploadDir, strconv.Itoa(userID), filename))
	w.WriteHeader(http.StatusNoContent)
}

func SetPrimaryPhotoHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	photoID := r.PathValue("id")

	tx, _ := db.DB.Begin()
	tx.Exec(`UPDATE photos SET is_primary=FALSE WHERE user_id=$1`, userID)
	result, _ := tx.Exec(
		`UPDATE photos SET is_primary=TRUE WHERE id=$1 AND user_id=$2`, photoID, userID)
	rows, _ := result.RowsAffected()
	if rows == 0 {
		tx.Rollback()
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}
	tx.Commit()
	w.WriteHeader(http.StatusOK)
}

func ReorderPhotosHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var ids []int
	if err := json.NewDecoder(r.Body).Decode(&ids); err != nil {
		http.Error(w, "Invalid body", http.StatusBadRequest)
		return
	}

	tx, _ := db.DB.Begin()
	for i, id := range ids {
		tx.Exec(`UPDATE photos SET order_index=$1 WHERE id=$2 AND user_id=$3`, i, id, userID)
	}
	tx.Commit()
	w.WriteHeader(http.StatusOK)
}

func GetUserPhotosHandler(w http.ResponseWriter, r *http.Request) {
    userID := r.PathValue("id")

    rows, err := db.DB.Query(
        `SELECT id, url, is_primary, order_index FROM photos
         WHERE user_id = $1 ORDER BY order_index ASC`, userID)
    if err != nil {
        http.Error(w, "DB error", http.StatusInternalServerError)
        return
    }
    defer rows.Close()

    photos := []Photo{}
    for rows.Next() {
        var p Photo
        rows.Scan(&p.ID, &p.URL, &p.IsPrimary, &p.OrderIndex)
        photos = append(photos, p)
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(photos)
}