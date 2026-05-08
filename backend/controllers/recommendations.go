package controllers

import (
	"backend/models"
	"encoding/json"
	"net/http"
	"sort"
	"log"
	"fmt"
	"strings"
	"strconv"
)

type Filters struct {
	Fields struct {
		Age        bool `json:"age"`
		LookingFor bool `json:"lookingFor"`
		Interests  bool `json:"interests"`
		Music      bool `json:"music"`
		Food       bool `json:"food"`
		Sport      bool `json:"sport"`
	} `json:"fields"`
	MatchBy   string  `json:"matchBy"`
	Location  string  `json:"city"`
	Distance  int     `json:"distance"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Radius    int     `json:"radius"`
}

// Recommendation struct
type Recommendation struct {
	ID int `json:"id"`
	Username string `json:"username"`
	Score int `json:"score"`
}
var userRecsCache = map[int][]Recommendation{}

func GetLocations(w http.ResponseWriter, r *http.Request) {
	locations, err := models.GetLocations()
	if err != nil {
		http.Error(w, "Failed to fetch locations", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(locations)
}


// Dismiss recommendation function
func DismissRecommendation(w http.ResponseWriter, r *http.Request) {
    userID, ok := GetUserID(r)
    if !ok {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    idStr := strings.TrimPrefix(r.URL.Path, "/recommendations/")
    dismissID, _ := strconv.Atoi(idStr)

    err := models.InsertDismiss(userID, dismissID)
    if err != nil {
        http.Error(w, "Failed to dismiss", http.StatusInternalServerError)
        return
    }
	err = models.RemoveRecommendation(userID, dismissID)
    if err != nil {
        http.Error(w, "Failed to remove from recommendation", http.StatusInternalServerError)
        return
    }
    w.WriteHeader(http.StatusNoContent)
}

// /recommendations Filter
func GetRecommendationsFilter(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	isBioCompleted, err := models.IsBioCompleted(userID)
	if err != nil {
		http.Error(w, "Failed to check profile", http.StatusInternalServerError)
		return
	}

	if !isBioCompleted {
		json.NewEncoder(w).Encode([]Recommendation{})
		return
	}

	// Define body struct with nested fields
	var body struct {
		Fields struct {
			Age        bool `json:"age"`
			LookingFor bool `json:"lookingFor"`
			Interests  bool `json:"interests"`
			Music      bool `json:"music"`
			Food       bool `json:"food"`
			Sport      bool `json:"sport"`
			//Gender     bool `json:"gender"` // optional, add if needed
		} `json:"fields"`
		MatchBy   string  `json:"matchBy"`
		Location  string  `json:"city"`
		Distance  int     `json:"distance"` 
		Latitude  float64 `json:"latitude"` 
		Longitude float64 `json:"longitude"`
		Radius    int     `json:"radius"`
	}

	if r.Body == nil {
		http.Error(w, "Empty body", http.StatusBadRequest)
		return
	}

	err = json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		log.Println("Decode error:", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// Assign Filters cleanly
	bioFilter := &Filters{
		Fields: struct {
			Age        bool `json:"age"`
			LookingFor bool `json:"lookingFor"`
			Interests  bool `json:"interests"`
			Music      bool `json:"music"`
			Food       bool `json:"food"`
			Sport      bool `json:"sport"`
		}{
			Age:        body.Fields.Age,
			LookingFor: body.Fields.LookingFor,
			Interests:  body.Fields.Interests,
			Music:      body.Fields.Music,
			Food:       body.Fields.Food,
			Sport:      body.Fields.Sport,
		},
		MatchBy:  body.MatchBy,
		Location: body.Location,
		Distance: body.Distance,
		Latitude:  body.Latitude,
		Longitude: body.Longitude,
		Radius: body.Radius,
	}
	fmt.Println("bio filter :", bioFilter)
	// Fetch user's bio
	userBio, err := models.GetBioByUserID(userID)
	if err != nil {
		http.Error(w, "Complete profile first", http.StatusBadRequest)
		return
	}

	// Fetch all users based on location / proximity filters
	var allUsers []*models.User
	if bioFilter.Latitude != 0 && bioFilter.Longitude != 0 && bioFilter.Radius > 0 { //if we have valid lat/lon and radius, we use proximity search
		allUsers, err = models.GetAllUsersByProximity(userID, bioFilter.Latitude, bioFilter.Longitude, float64(bioFilter.Radius))
		if err != nil {
			http.Error(w, "Failed to get users by proximity", http.StatusBadRequest)
			return
		}
	} else if bioFilter.Location == "" && bioFilter.Distance == 0 {
		allUsers, err = models.GetAllUsers(userID)
		if err != nil {
			http.Error(w, "Failed to get all users", http.StatusBadRequest)
			return
		}
	} else if bioFilter.Location == "" && bioFilter.Distance != 0 {
		allUsers, err = models.GetAllUsersDistance(userID, bioFilter.Distance, userBio.Location)
		if err != nil {
			http.Error(w, "Failed to get users by distance", http.StatusBadRequest)
			return
		}
	} else if bioFilter.Location != "" {
		allUsers, err = models.GetAllUsersLocation(userID, bioFilter.Location)
		if err != nil {
			http.Error(w, "Failed to get users by location", http.StatusBadRequest)
			return
		}
	} else {
		allUsers, err = models.GetAllUsers(userID)
		if err != nil {
			http.Error(w, "Failed to get recommended users", http.StatusBadRequest)
			return
		}
	}

	// Scoring candidates
	type scored struct {
		ID       int
		Score    int
		Username string
	}

	var candidates []scored
	for _, c := range allUsers {
		username := ""
		if c.Username.Valid {
			username = c.Username.String
		}

		cBio, err := models.GetBioByUserID(c.ID)
		if err != nil {
			continue
		}

		isConnected, err := models.IsConnectionBetween(userID, c.ID)
		if err != nil {
			log.Println("Error checking connection:", err)
			continue
		}
		if isConnected { //we check if they are already connected, if yes, skip
			continue
		}

		isPending, err := models.IsPendingBetween(userID, c.ID)
		if err != nil {
			log.Println("Error checking pending request:", err)
			continue
		}
		if isPending {
			continue
		}

		isNotDismissed, err := models.IsNotDismissRecommendation(userID, c.ID)
		if err != nil {
			log.Println("Error checking dismiss Recommendation:", err)
			continue
		}
		if !isNotDismissed {
			continue
		}

		score := scoreCandidateFilter(userBio, cBio, bioFilter)
		if score > 0 && c.ID != userID {
			candidates = append(candidates, scored{ID: c.ID, Score: score, Username: username})
		}
	}

	// Sort candidates by score descending
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].Score > candidates[j].Score })

	// Limit top 10 results
	limit := 10
	if len(candidates) < limit {
		limit = len(candidates)
	}

	var recIDs []int
	for _, s := range candidates[:limit] {
		err = models.InsertRecommendation(userID, s.ID)
		if err != nil {
			log.Println("Error insert Recommendation:", err)
			continue
		}
		recIDs = append(recIDs, s.ID)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(recIDs)
}

// Score candidates based on 5+ bio points with advanced matching algorithm
func scoreCandidateFilter(userBio, candidateBio *models.Bio, filters *Filters) int {
	score := 0
	matchCount := 0 // 

	var targetCity string
	if filters.Location != "" {
		targetCity = filters.Location
	} else {
		targetCity = userBio.Location
	}
	targetCityL := strings.ToLower(strings.TrimSpace(targetCity))
	candidateLocation := strings.ToLower(strings.TrimSpace(candidateBio.Location))

	// LOCATION: Critical matching factor
	if targetCityL != "" && candidateLocation != "" && targetCityL == candidateLocation {
		score += 40 // increased from 30
		matchCount++
		if filters.MatchBy == "location" {
			score += 15 // increased from 10
		}
	}

	normalize := func(items []string) []string {
		var out []string
		for _, v := range items {
			v = strings.ToLower(strings.TrimSpace(v))
			if v != "" {
				out = append(out, v)
			}
		}
		return out
	}

	countIntersect := func(a, b []string) int {
		m := map[string]bool{}
		for _, v := range normalize(a) {
			m[v] = true
		}
		cnt := 0
		for _, v := range normalize(b) {
			if m[v] {
				cnt++
			}
		}
		return cnt
	}

	// SPORTS: High priority (shared activities)
	if filters.Fields.Sport {
		sportMatch := countIntersect(userBio.InterestSport, candidateBio.InterestSport)
		if sportMatch > 0 {
			score += sportMatch * 12 // increased from 10
			matchCount++
		}
	}

	// MUSIC: Medium-high priority (personal taste indicator)
	if filters.Fields.Music {
		musicMatch := countIntersect(userBio.InterestMusic, candidateBio.InterestMusic)
		if musicMatch > 0 {
			score += musicMatch * 6 // increased from 5
			matchCount++
		}
	}

	// FOOD: Medium priority (lifestyle compatibility)
	if filters.Fields.Food {
		foodMatch := countIntersect(userBio.InterestFood, candidateBio.InterestFood)
		if foodMatch > 0 {
			score += foodMatch * 6 // increased from 5
			matchCount++
		}
	}

	// INTERESTS: General compatibility
	if filters.Fields.Interests {
		interestMatch := countIntersect(userBio.Interests, candidateBio.Interests)
		if interestMatch > 0 {
			score += interestMatch * 6 // increased from 5
			matchCount++
		}
	}

	// AGE: Critical for compatibility
	if filters.Fields.Age {
		ageDiff := userBio.Age - candidateBio.Age
		if ageDiff < 0 {
			ageDiff = -ageDiff
		}
		
		ageScore := 0
		switch {
		case ageDiff == 0:
			ageScore = 15 // increased from 10
		case ageDiff <= 2:
			ageScore = 10 // increased from 7
		case ageDiff <= 5:
			ageScore = 6 // increased from 4
		case ageDiff <= 10:
			ageScore = 3 // increased from 2
		case ageDiff > 15:
			// Penalty for very large age difference
			score -= 10
			return 0
		}
		if ageScore > 0 {
			score += ageScore
			matchCount++
		}
	}

	// LOOKING FOR: Critical alignment indicator
	if filters.Fields.LookingFor {
		if userBio.LookingFor.Valid && candidateBio.LookingFor.Valid && 
		   strings.EqualFold(strings.TrimSpace(userBio.LookingFor.String), strings.TrimSpace(candidateBio.LookingFor.String)) {
			score += 30 // increased from 20
			matchCount++
		}
	}

	// SYNERGY BONUS: Multiple matching categories boost overall compatibility
	if matchCount >= 3 {
		synergyBonus := matchCount * 5
		score += synergyBonus
	}

	// GENDER consideration: Prefer mentioned gender if available
	// (this is a soft preference, not a hard filter)
	if userBio.Gender != "" && candidateBio.Gender != "" {
		// Bonus for explicit gender preferences matching
		genderMatches := strings.EqualFold(userBio.Gender, candidateBio.Gender)
		if genderMatches {
			score += 10
		}
	}

	// Minimum threshold: reject if score too low
	if score < 15 { // increased from 10
		return 0
	}

	return score
}
