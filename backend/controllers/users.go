package controllers

import (
	"backend/models"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"database/sql"
	"fmt"
	"log"
)

type UserResponse struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	ProfilePicture string `json:"profilePicture,omitempty"`
}
type ProfileResponse struct {
	ID             int    `json:"id"`
	AboutMe        string `json:"aboutMe"`
	LookingFor 	   string `json:"lookingFor,omitempty"`
}
type BioResponse struct {
	ID             int    `json:"id"`
	Age			   int 	`json:"age"`
	Gender        string `json:"gender"`
	Location string `json:"location"`
	Interests []string `json:"interests"`
	FavoriteFood []string `json:"favoriteFood"`
	FavoriteMusic []string `json:"favoriteMusic"`
	FavoriteSport []string `json:"favoriteSport"`
}

func DisconnectUser(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	targetID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
    err = models.InsertDismiss(targetID, userID)
    if err != nil {
        http.Error(w, "Failed to dismiss", http.StatusInternalServerError)
        return
    }

	err = models.DeleteConnection(userID, targetID)
	if err != nil {
		http.Error(w, "Failed to disconnect", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func IsUserIDUnique(userID int, connections []models.Connection) bool {
	for _, conn := range connections {
		if conn.UserID == userID {
			return true
		}
	}
	return false
}
func ExistsRecommendation(userID int, recs []Recommendation) bool {
	for _, r := range recs {
		if r.ID == userID {
			return true
		}
	}
	return false
}

func IsViewProfile(userID, viewUserID int) (bool, error) {
	//  Cache missing OR not found in cache → fallback to DB
	// check connection (both directions)
	isConnected, err := models.IsPendingConnectionBetween(userID, viewUserID)
	if err != nil {
		return false, err
	}

	// check pending
	isPending, err := models.IsPendingBetween(userID, viewUserID)
	if err != nil {
		return false, err
	}

	// check recommendation (NOT dismissed)
	isRecommendation, err := models.IsRecommendationBetween(userID, viewUserID)
	if err != nil {
		return false, err
	}

	if isConnected || isPending || isRecommendation {
		return true, nil
	}

	//  Not allowed
	return false, nil
}

func getID(r *http.Request) (int, error) {
	return strconv.Atoi(r.PathValue("id"))
}
// handler for endpoint /users/{id}
func GetUser(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	userID, ok := GetUserID(r)
	log.Println("userID:", userID, "ok:", ok)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	// Check user exists
	user, err := models.GetUserByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	// Check profile completed
	isBioCompleted, err := models.IsBioCompleted(id) // id=userID
	if err != nil {
		http.Error(w, "Failed to check profile", http.StatusInternalServerError)
		return
	}
	if !isBioCompleted {
		json.NewEncoder(w).Encode([]UserResponse{})
		return
	}

	resp := map[string]interface{}{
		"id": user.ID,
		"name": user.Username.String,
	}
	if id == userID {
		resp["email"] = user.Email
	}

	if user.ProfilePicture.Valid {
		resp["profilePicture"] = user.ProfilePicture.String
	}


	json.NewEncoder(w).Encode(resp)
}
// handler for endpoint /users/{id}/proflie
func GetUserProfile(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	userID, ok := GetUserID(r)
	log.Println("userID:", userID, "ok:", ok)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	// Check user exists
	_, err = models.GetUserByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	// Check profile completed
	isBioCompleted, err := models.IsBioCompleted(id) // id=userID
	if err != nil {
		http.Error(w, "Failed to check profile", http.StatusInternalServerError)
		return
	}
	if !isBioCompleted {
		json.NewEncoder(w).Encode([]ProfileResponse{})
		return
	}
	validViewProfile, err := IsViewProfile(userID, id)
	if err != nil {
		http.Error(w, "Invalid to see user profile", http.StatusBadRequest)
		return
	}
	if id == userID {
		validViewProfile = true
	}
	if !validViewProfile {
		http.Error(w, "Invalid to see user profile", http.StatusNotFound)
		return
	}
	bio, err := models.GetBioByUserID(id)
	if err != nil {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	resp := map[string]interface{}{
		"id":      id,
		"aboutMe": bio.AboutMe.String,
		"lookingFor": bio.LookingFor.String,
	}

	json.NewEncoder(w).Encode(resp)
}
// handler for endpoint /users/{id}/bio
func GetUserBio(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	// Check user exists
	_, err = models.GetUserByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	isBioCompleted, err := models.IsBioCompleted(id) // id=userID
	if err != nil {
		http.Error(w, "Failed to check profile", http.StatusInternalServerError)
		return
	}
	if !isBioCompleted {
		json.NewEncoder(w).Encode([]BioResponse{})
		return
	}
	validViewProfile, err := IsViewProfile(userID, id)
	if err != nil {
		http.Error(w, "Invalid to see user profile", http.StatusBadRequest)
		return
	}
	if id == userID {
		validViewProfile = true
	}
	if !validViewProfile {
		http.Error(w, "Invalid to see user profile", http.StatusBadRequest)
		return
	}

	bio, err := models.GetBioByUserID(id)
	if err != nil {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}
	resp := map[string]interface{}{
		"id":            id,
		"age":           bio.Age,
		"gender":        bio.Gender,
		"location":      bio.Location,
		"interests":     bio.Interests,
		"favoriteFood":  bio.InterestFood,
		"favoriteMusic": bio.InterestMusic,
		"favoriteSport": bio.InterestSport,
	}

	json.NewEncoder(w).Encode(resp)
}

// Handler for endpoint /me
func GetMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	user, err := models.GetUserByID(userID)
	if err != nil {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}
	resp := map[string]interface{}{
		"id":             user.ID,
		"name":           user.Username.String,
		"profilePicture": user.ProfilePicture.String,
		"email": 		  user.Email,
	}

	json.NewEncoder(w).Encode(resp)
}


// Handler for endpoint /me/profile
func GetMeProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	// Check profile completed
	isBioCompleted, err := models.IsBioCompleted(userID) // id=userID
	if err != nil {
		http.Error(w, "Failed to check profile", http.StatusNotFound)
		return
	}
	if !isBioCompleted {
		json.NewEncoder(w).Encode([]ProfileResponse{})
		return
	}

	bio, err := models.GetBioByUserID(userID)
	if err != nil {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	resp := map[string]interface{}{
		"id":        userID,
		"aboutMe":   bio.AboutMe.String,
		"lookingFor": bio.LookingFor.String,
	}

	json.NewEncoder(w).Encode(resp)
}


// Handler for endpoint /me/bio
func GetMeBio(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	isBioCompleted, err := models.IsBioCompleted(userID) // id=userID
	if err != nil {
		http.Error(w, "Failed to check profile", http.StatusNotFound)
		return
	}
	if !isBioCompleted {
		json.NewEncoder(w).Encode([]BioResponse{})
		return
	}

	bio, err := models.GetBioByUserID(userID)
	if err != nil {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}
	fmt.Println(" bio.Gender,", bio.Gender)
	resp := map[string]interface{}{
		"id":            userID,
		"age":           bio.Age,
		"gender":        bio.Gender,
		"location":      bio.Location,
		"interests":     bio.Interests,
		"favoriteFood":  bio.InterestFood,
		"favoriteMusic": bio.InterestMusic,
		"favoriteSport": bio.InterestSport,
	}

	json.NewEncoder(w).Encode(resp)
}


// /users/{id}, /users/{id}/profile, /users/{id}/bio
func UserHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/users/")
	parts := strings.Split(path, "/")
	if len(parts) == 0 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(parts[0])
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	if len(parts) == 1 {
		user, err := models.GetUserByID(id)
		if err != nil {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}
		// json.NewEncoder(w).Encode(user)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id": user.ID,
			"name": user.Username.String,
			"profilePicture": user.ProfilePicture.String,
		})
		return
	}

	switch parts[1] {
	case "profile":
		bio, err := models.GetBioByUserID(id)
		if err != nil {
			http.Error(w, "Profile not found", http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"aboutMe":    bio.AboutMe.String,
			"lookingFor": bio.LookingFor.String,
		})
	case "bio":
		bio, err := models.GetBioByUserID(id)
		if err != nil {
			http.Error(w, "Bio not found", http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(bio)
	default:
		http.Error(w, "Invalid path", http.StatusBadRequest)
	}
}
func UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var body struct {
		AboutMe    string `json:"aboutMe"`
		LookingFor string `json:"lookingFor"`
		Name      string   `json:"name"`
		Age           *int     `json:"age"`
		Gender      string   `json:"gender"`
		Location      string   `json:"location"`
		Interests     []string `json:"interests"`
		FavoriteFood  []string `json:"favoriteFood"`
		FavoriteMusic []string `json:"favoriteMusic"`
		FavoriteSport []string `json:"favoriteSport"`
	}

	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		http.Error(w, "Invalid body", http.StatusBadRequest)
		return
	}
	userName := &models.User{
		ID: userID,
		Username: sql.NullString{String: body.Name, Valid: true},//body.Name,
	}
	err = models.UpdateUsername(userName)
	if err != nil {
		http.Error(w, "Failed to update profile", http.StatusInternalServerError)
		return
	}


	bio := &models.Bio{
		UserID:     userID,
		AboutMe:    sql.NullString{String: body.AboutMe, Valid: true},
		LookingFor: sql.NullString{String: body.LookingFor, Valid: true},
		Gender:     body.Gender,
		Location:   body.Location,
		Interests:  body.Interests,
		InterestFood:  body.FavoriteFood,
		InterestMusic: body.FavoriteMusic,
		InterestSport: body.FavoriteSport,
	}

	// Initialize empty arrays to prevent NULL in database
	if bio.Interests == nil {
		bio.Interests = []string{}
	}
	if bio.InterestFood == nil {
		bio.InterestFood = []string{}
	}
	if bio.InterestMusic == nil {
		bio.InterestMusic = []string{}
	}
	if bio.InterestSport == nil {
		bio.InterestSport = []string{}
	}

	if body.Age != nil {
		bio.Age = *body.Age
	} else {
		existingBio, err := models.GetBioByUserID(userID)
		if err == nil {
			bio.Age = existingBio.Age
		}
	}

	err = models.CreateOrUpdateBio(bio)
	if err != nil {
		http.Error(w, "Failed to update profile", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

