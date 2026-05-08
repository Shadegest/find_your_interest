package models

import (
	"backend/db"
	"database/sql"
	"math"
	"fmt"
)

type User struct {
	ID             int	`json:"id"`
	Email          string `json:"email"`
	PasswordHash   string `json:"passwordhash"`
	FirstName      sql.NullString `json:"firstname"`
	LastName       sql.NullString	`json:"lastname"`
	Username       sql.NullString 	`json:"username"`
	ProfilePicture sql.NullString 	`json:"profilepicture"`
	Location       sql.NullString 	`json:"location"`
}

type NullString struct {
    String string
    Valid  bool
}
func UpdateUsername(u *User) error {
	_, err := db.DB.Exec(
		`UPDATE users SET username = $1 WHERE id = $2`,
		u.Username, u.ID,
		)
		if err != nil {
		return err
		}
	return nil

}
// Create user
func CreateUser(u *User) error {
	err := db.DB.QueryRow(
		`INSERT INTO users(email,password_hash) VALUES($1,$2) RETURNING id`,
		u.Email, u.PasswordHash,
	).Scan(&u.ID)
	if err != nil {
		return err
	}
	_, err = db.DB.Exec(`
	INSERT INTO user_bio(user_id) VALUES($1)`,u.ID,)
	if err != nil {
		return err
	}
	return nil
}

// Get user by email
func GetUserByEmail(email string) (*User, error) {
	u := &User{}
	err := db.DB.QueryRow(
		`SELECT id,email,password_hash,first_name,last_name,username,profile_picture,city FROM users WHERE email=$1`,
		email,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FirstName, &u.LastName, &u.Username, &u.ProfilePicture, &u.Location)
	return u, err
}

// Get user by ID
func GetUserByID(id int) (*User, error) {
	u := &User{}
	err := db.DB.QueryRow(
		`SELECT id,email,password_hash,first_name,last_name,username,profile_picture,city FROM users WHERE id=$1`,
		id,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FirstName, &u.LastName, &u.Username, &u.ProfilePicture, &u.Location)
	return u, err
}

// Get user name by ID
func GetUsernameByID(userID int) (string, error) {
	var username string
	err := db.DB.QueryRow(`SELECT username FROM users WHERE id=$1`, userID).Scan(&username)
	if err != nil {
		return "", err
	}
	return username, nil
}
// Get all users except one
func GetAllUsers(excludeID int) ([]*User, error) {

	rows, err := db.DB.Query(`
		SELECT 
			u.id,
			u.email,
			u.password_hash,
			u.first_name,
			u.last_name,
			u.username,
			u.profile_picture,
			b.locations
		FROM users u
		LEFT JOIN user_bio b 
			ON b.user_id = u.id
		WHERE u.id != $1
	`, excludeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*User
	for rows.Next() {
		u := &User{}
		err := rows.Scan(
			&u.ID,
			&u.Email,
			&u.PasswordHash,
			&u.FirstName,
			&u.LastName,
			&u.Username,
			&u.ProfilePicture,
			&u.Location,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	return users, nil
}

// Get all users except one
func GetAllUsersLocation(excludeID int, location string) ([]*User, error) {
	rows, err := db.DB.Query(`SELECT 
		u.id,
		u.email,
		u.password_hash,
		u.first_name,
		u.last_name,
		u.username,
		u.profile_picture,
		b.locations FROM users u 
		LEFT JOIN user_bio b ON b.user_id = u.id 
		WHERE u.id != $1
		AND LOWER(b.locations) = LOWER($2)`, excludeID, location)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*User
	for rows.Next() {
		u := &User{}
		rows.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FirstName, &u.LastName, &u.Username, &u.ProfilePicture, &u.Location)
		users = append(users, u)
	}
	return users, nil
}
// Get all users except one
func GetAllUsersDistance(excludeID, distance int, userLocation string) ([]*User, error) {
	fmt.Println("Start get user distance excludeID, distance int, userLocation ", excludeID, distance, userLocation)
	rows, err := db.DB.Query(`
		SELECT 
			u.id,
			u.email,
			u.password_hash,
			u.first_name,
			u.last_name,
			u.username,
			u.profile_picture,
			b.locations
		FROM users u
		LEFT JOIN user_bio b 
			ON b.user_id = u.id
		WHERE u.id != $1
	`, excludeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*User
	for rows.Next() {
		u := &User{}
		err := rows.Scan(
			&u.ID,
			&u.Email,
			&u.PasswordHash,
			&u.FirstName,
			&u.LastName,
			&u.Username,
			&u.ProfilePicture,
			&u.Location,
		)
		if err != nil {
			return nil, err
		}
		if !u.Location.Valid {
			continue
		}
		dis, err := CalculateDistance(userLocation, u.Location.String) 
		if err != nil {
			return nil, err
		}
		if float64(distance) >= dis {
			users = append(users, u)
		}
	}
	return users, nil
}
// // Caculate distance (Simple Euclidean)

func CalculateDistance(location, userLocation string) (float64, error) {
	var lat1, lon1, lat2, lon2 float64
	fmt.Println("Start calculate Dis location, userLocation ",location, userLocation )

	err := db.DB.QueryRow(
		`SELECT latitude, longitude FROM locations WHERE city = $1`,
		location,
	).Scan(&lat1, &lon1)
	if err != nil {
		return 0, err
	}

	err = db.DB.QueryRow(
		`SELECT latitude, longitude FROM locations WHERE city = $1`,
		userLocation,
	).Scan(&lat2, &lon2)
	if err != nil {
		return 0, err
	}
	fmt.Println("lat1, lon1, lat2, lon2 float64",lat1, lon1, lat2, lon2 )
	// Euclidean distance in degrees (lat and lon are in degrees, So the result is also in degrees, not km)
	distDegrees := math.Sqrt(
		math.Pow(lat2-lat1, 2) +
			math.Pow(lon2-lon1, 2),
	)

	// Convert to km (1 degree ≈ 111 km (latitude))
	distKm := distDegrees * 111

	// distKm := math.Sqrt(x*x+y*y) * 111
	fmt.Println("distKm := distDegrees * 111",distKm)
	return distKm, nil
}


func GetAllUsersByProximity(excludeID int, latitude, longitude, radiusKm float64) ([]*User, error) { // we get all users and then filter by proximity using Haversine formula
	rows, err := db.DB.Query(`
		SELECT 
			u.id,
			u.email,
			u.password_hash,
			u.first_name,
			u.last_name,
			u.username,
			u.profile_picture,
			b.locations
		FROM users u
		LEFT JOIN user_bio b ON b.user_id = u.id
		WHERE u.id != $1
	`, excludeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*User
	for rows.Next() {
		u := &User{}
		err := rows.Scan(
			&u.ID,
			&u.Email,
			&u.PasswordHash,
			&u.FirstName,
			&u.LastName,
			&u.Username,
			&u.ProfilePicture,
			&u.Location,
		)
		if err != nil {
			return nil, err
		}
		if !u.Location.Valid {
			continue
		}

		distance, err := CalculateDistanceFromCoords(latitude, longitude, u.Location.String)
		if err != nil {
			continue
		}
		if distance <= radiusKm {
			users = append(users, u)
		}
	}
	return users, nil
}

type City struct {
	ID int
	Name string
	Latitude int
	Longitude int

}

func CalculateDistanceFromCoords(latitude, longitude float64, location string) (float64, error) { // we calculate distance from given lat/lon to the location's lat/lon using Haversine formula
	var lat2, lon2 float64

	err := db.DB.QueryRow(
		`SELECT latitude, longitude FROM locations WHERE city = $1`,
		location,
	).Scan(&lat2, &lon2)
	if err != nil {
		return 0, err
	}

	// return distKm, nil
	const R = 6371 // Earth radius in km
	dLat := (lat2 - latitude) * math.Pi / 180
	dLon := (lon2 - longitude) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(latitude*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return R * c, nil
}

// Get current picture path
func GetUserProfilePicture(userID int) (string, error) {
	var path string

	err := db.DB.QueryRow(`
		SELECT profile_picture
		FROM users
		WHERE id = $1
	`, userID).Scan(&path)

	if err == sql.ErrNoRows {
		return "", nil
	}

	return path, err
}
// Remove picture from DB
func RemoveProfilePicture(userID int) error {

	_, err := db.DB.Exec(`
		UPDATE users
		SET profile_picture = NULL
		WHERE id = $1
	`, userID)

	return err
}
