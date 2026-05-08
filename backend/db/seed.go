	package db

import (
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"math/rand"
	"time"
	"os"
	"log"
	"database/sql"
	"bufio"
	"strings"
	"strconv"

	_ "github.com/lib/pq"
)


func randomFromArray(arr []string) string {
	return arr[rand.Intn(len(arr))]
}

// Randomly selects between 1 to 3 unique items from the array
func randomFromArrayA(arr []string) []string {
	// Seed the random number generator
	rand.Seed(time.Now().UnixNano())

	// Determine how many items to select (1 to 3)
	numItems := rand.Intn(3) + 1

	// Shuffle the array to ensure randomness
	shuffledArr := make([]string, len(arr))
	copy(shuffledArr, arr) // Copy the original array to avoid modifying it
	rand.Shuffle(len(shuffledArr), func(i, j int) {
		shuffledArr[i], shuffledArr[j] = shuffledArr[j], shuffledArr[i]
	})

	// Return the first `numItems` elements from the shuffled array
	return shuffledArr[:numItems]
}

func randomLat() float64 {
	return rand.Float64()*180 - 90
}

func randomLng() float64 {
	return rand.Float64()*360 - 180
}

func randomAge() int {
	return rand.Intn(50-18+1) + 18
}
func Seed() error {
	rand.Seed(time.Now().UnixNano())

	connStr := os.Getenv("DATABASE_URL")
	
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	
	cwd, _ := os.Getwd()
	log.Println("Current working directory:", cwd)

	// Insert data from file
	if err := insertLocationsFromFile(db, "data.txt"); err != nil {
		log.Fatal("Failed to insert locations:", err)
	}


	// Make sure the users are unique and do not conflict with existing ones
	for i := 1; i < 200; i++ {
		// Hash password
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte("Pass123@"), 12)
		//hashedPassword, err := bcrypt.GenerateFromPassword([]byte("a"), 12)
		
		if err != nil {
			log.Fatal(err)
		}
		city := randomFromArray([]string{"Helsinki", "Espoo", "Tampere", "Vantaa", "Oulu", "Jyväskylä", "Kuopio", "Lahti",
			"Pori", "Joensuu", "Kouvola", "Lappeenranta", "Vaasa", "Hämeenlinna", "Seinäjoki", "Rovaniemi",  "Porvoo", "Mikkeli", "Salo", "Turku"})

		// Unique email based on index
		email := fmt.Sprintf("user%d@gmail.com", i) // Ensure uniqueness user0@gmail.com"  , rand.Intn(1000)
		//email := fmt.Sprintf("%d", i) // Ensure uniqueness user0@gmail.com"  , rand.Intn(1000)
		username := fmt.Sprintf("user_%d", i)
		profilePicture := "/static/uploads/user_picture.png"

		var userID int

		// Insert user with unique email
		err = db.QueryRow(
			`INSERT INTO "users"(email, password_hash, username, first_name, last_name, profile_picture, city)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)
			 RETURNING id`,
			email, string(hashedPassword), username, randomLat(), randomLng(), profilePicture,
			city,
		).Scan(&userID)

		if err != nil {
			log.Fatal(err)
		}

		coml := true

		// Insert bio
		_, err = db.Exec(
			`INSERT INTO "user_bio"(
				user_id,
				interests,
				interest_sport,
				interest_music,
				interest_food,
				about_me,
				looking_for,
				lifestyle,
				age,
				gender,
				locations,
				completed
			)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
			userID,
			randomFromArrayA([]string{"music", "travel", "tech", "kooking", "sport"}),//"{music,travel,tech}",
			randomFromArrayA([]string{"gaming", "hiking", "sky", "snowboard", "tennis","fotboll"}),//"{gaming,hiking}",
			randomFromArrayA([]string{"rock", "pop", "jazz", "classical", "rap", "acoustic",}),//"{rock,pop}",
			randomFromArrayA([]string{"italian", "thai", "vegan", "japanese cuisine", "indian", "korean", "fast food",}),//""{italian,thai}",
			// About me
			randomFromArray([]string{
				"Hi! I'm someone who enjoys learning new things and meeting interesting people. I like technology, reading, and spending time outdoors.",
				"I am passionate about technology and continuous learning. I enjoy solving problems, building useful projects, and improving my skills every day.",
				"Hello! I'm a curious person who loves exploring new ideas. In my free time I enjoy movies, music, and discovering new places.",
				"I enjoy working with technology and building things on the web. I'm always excited to learn new tools and improve my coding skills.",
				"A lifelong learner who enjoys creativity, technology, and meaningful conversations.",
				"I believe growth comes from challenges. I'm always trying to learn something new and become better every day.",
				"Coffee lover ☕, tech enthusiast 💻, and always curious about how things work.",
				"I enjoy turning ideas into reality. Whether it's writing, coding, or designing, creating things makes me happy.",
				"I enjoy connecting with people, sharing ideas, and learning from different perspectives.",
				"Explorer of ideas, builder of things, and believer in continuous improvement.",
				}),
			randomFromArray([]string{"friendship", "professional", "housing", "hobbies", "health", "academic", "dating"}),
			randomFromArray([]string{"active", "relaxed"}),
			randomAge(),
			randomFromArray([]string{"Male", "Female", "Not specified"}),
			city,
			coml,
		)

		if err != nil {
			log.Fatal(err)
		}
	}

	fmt.Println("Seeding complete ✅")
	return nil
}


// Insert data from data.txt file to locations table
func insertLocationsFromFile(db *sql.DB, filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("cannot open file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	// Prepare statement for inserting data
	stmt, err := db.Prepare("INSERT INTO locations (city, latitude, longitude) VALUES ($1, $2, $3)")
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %v", err)
	}
	defer stmt.Close()

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// Split by comma
		parts := strings.Split(line, ",")
		if len(parts) != 3 {
			log.Println("Skipping invalid line:", line)
			continue
		}

		city := strings.TrimSpace(parts[0])

		// Parse latitude and longitude as float64
		latFloat, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
		if err != nil {
			log.Println("Invalid latitude for line:", line)
			continue
		}
		longFloat, err := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
		if err != nil {
			log.Println("Invalid longitude for line:", line)
			continue
		}

		// Insert into DB directly as float
		_, err = stmt.Exec(city, latFloat, longFloat)
		if err != nil {
			log.Println("Failed to insert line:", line, err)
			continue
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading file: %v", err)
	}

	return nil
}