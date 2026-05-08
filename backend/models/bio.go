package models

import (
	"backend/db"
	"database/sql"
	"encoding/json"

	"github.com/lib/pq"
)


type Bio struct {
	UserID          int `json:"id"`
	Age 			int `json:"age"`
	Gender			string `json:"gender"`
	Interests 		[]string `json:"interests"`
	InterestMusic   []string `json:"favoriteMusic"`
	InterestFood    []string `json:"favoriteFood"`
	InterestSport []string `json:"favoriteSport"`
	AboutMe         sql.NullString `json:"aboutMe"`
	LookingFor      sql.NullString `json:"lookingFor"`
	Location		string `json:"location"`
	OtherData       map[string]interface{} `json:"otherdata"`
}
type Location struct {
	ID        int     `json:"id"`
	City      string  `json:"city"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func GetLocations() ([]Location, error) {
	rows, err := db.DB.Query("SELECT id, city, latitude, longitude FROM locations ORDER BY city ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var locations []Location
	for rows.Next() {
		var l Location
		err := rows.Scan(&l.ID, &l.City, &l.Latitude, &l.Longitude)
		if err != nil {
			return nil, err
		}
		locations = append(locations, l)
	}

	return locations, nil
}

func UploadPicture(userID int, path string) error {
	_, err := db.DB.Exec(
		`UPDATE users SET profile_picture=$1 WHERE id=$2`,
		"/"+path,
		userID,
	)
	return err
}
// Check bio completed
func IsBioCompleted(userID int) (bool, error) {
	var result bool
	err := db.DB.QueryRow(`
	SELECT completed FROM user_bio WHERE user_id = $1
	`, userID).Scan(&result)
	if err != nil {
		return result, err
	}
	return result, nil
}

// Insert data to talbe user_bio
func CreateOrUpdateBio(b *Bio) error {
	otherDataJSON, err := json.Marshal(b.OtherData)
	if err != nil {
		return err
	}

	_, err = db.DB.Exec(`
	INSERT INTO user_bio(
		user_id,
		interest_music,
		interest_food,
		interest_sport,
		interests,
		about_me,
		looking_for,
		age,
		gender,
		locations,
		completed,
		other_data
	)
	VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
	ON CONFLICT(user_id) DO UPDATE SET
		interest_music=$2,
		interest_food=$3,
		interest_sport=$4,
		interests=$5,
		about_me=$6,
		looking_for=$7,
		age=$8,
		gender=$9,
		locations=$10,
		completed=$11,
		other_data=$12
	`,
		b.UserID,
		pq.Array(b.InterestMusic),
		pq.Array(b.InterestFood),
		pq.Array(b.InterestSport),
		pq.Array(b.Interests),
		b.AboutMe,
		b.LookingFor,
		b.Age,
		b.Gender,
		b.Location,
		true,
		otherDataJSON,
	)

	return err
}


// Get bio by user ID
func GetBioByUserID(userID int) (*Bio, error) {
	b := &Bio{UserID: userID}
	var otherData []byte
	err := db.DB.QueryRow(`
	SELECT interests,interest_music,interest_food,interest_sport,about_me,looking_for,locations,age,gender,other_data
	FROM user_bio WHERE user_id=$1
	`, userID).Scan(pq.Array(&b.Interests), pq.Array(&b.InterestMusic), pq.Array(&b.InterestFood), pq.Array(&b.InterestSport), &b.AboutMe, &b.LookingFor, &b.Location, &b.Age, &b.Gender,&otherData)
	if err != nil {
		return nil, err
	}
	if len(otherData) > 0 {
		json.Unmarshal(otherData, &b.OtherData)
	}
	return b, nil
}
