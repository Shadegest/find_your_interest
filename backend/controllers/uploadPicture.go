package controllers

import (
	"backend/models"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"fmt"
)

const maxUploadSize = 5 << 20 // 5MB

func randomFilename() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func UploadProfilePictureHandler(w http.ResponseWriter, r *http.Request) {

	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)

	file, _, err := r.FormFile("profile_pic")
	//file, _, err := formData.append("profile_pic", file);
	if err != nil {
		http.Error(w, "Invalid file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	buffer, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Failed reading file", http.StatusInternalServerError)
		return
	}

	fileType := http.DetectContentType(buffer)
	fmt.Println("Image file type:", fileType)


	img, format, err := image.Decode(bytes.NewReader(buffer))
	if err != nil {
		http.Error(w, "Invalid image", http.StatusBadRequest)
		return
	}

	os.MkdirAll("static/uploads", os.ModePerm)

	filename := randomFilename()

	var path string
	var out *os.File

	if format == "png" {
		path = filepath.Join("static/uploads", filename+".png")
		out, err = os.Create(path)
		if err != nil {
			http.Error(w, "Failed saving file", http.StatusInternalServerError)
			return
		}
		defer out.Close()
		png.Encode(out, img)

	} else {
		path = filepath.Join("static/uploads", filename+".jpg")
		out, err = os.Create(path)
		if err != nil {
			http.Error(w, "Failed saving file", http.StatusInternalServerError)
			return
		}
		defer out.Close()
		jpeg.Encode(out, img, &jpeg.Options{Quality: 85})
	}

	err = models.UploadPicture(userID, path)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]string{
		"url": "/" + path,
	})
}

func DeleteProfilePictureHandler(w http.ResponseWriter, r *http.Request) {

	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	//  Get current image path from DB
	path, err := models.GetUserProfilePicture(userID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Nothing to delete
	if path == "" {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "No profile picture",
		})
		return
	}

	// Remove file from disk
	err = os.Remove(path)
	if err != nil && !os.IsNotExist(err) {
		http.Error(w, "Failed to delete file", http.StatusInternalServerError)
		return
	}

	// Remove picture from DB
	err = models.RemoveProfilePicture(userID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	//  Return success
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Profile picture deleted",
	})
}
