package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect() {
	fmt.Println(os.Getenv("DATABASE_URL")) // 127.0.0.1:5432
	connStr := os.Getenv("DATABASE_URL")
	
	if connStr == "" {
		connStr = "postgres://backend_user:backend_pass@localhost:5432/backend_db?sslmode=disable"
	}
	var err error
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		panic(err)
	}

	if err := DB.Ping(); err != nil {
		panic(err)
	}
	fmt.Println("Connected to PosgreSQL")
}
// CheckTablesExist iterates through a list of table names and checks if each exists
func CheckTablesExist(tables []string) error {
	for _, table := range tables {
		exists, err := TableExists(table)
		if err != nil {
			return fmt.Errorf("error checking table %s: %w", table, err)
		}
		if !exists {
			fmt.Printf("Table %s does NOT exist\n", table)
			// optionally create table here if needed
		} else {
			fmt.Printf("Table %s exists\n", table)
		}
	}
	return nil
}

// tableExists checks if a single table exists in the current database
func TableExists(tableName string) (bool, error) {
	var exists bool
	query := `
	SELECT EXISTS (
		SELECT 1
		FROM information_schema.tables
		WHERE table_schema = 'public' AND table_name = $1
	);`
	err := DB.QueryRow(query, tableName).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func UserExistsByID(id int) (bool, error) {
	var exists bool

	query := `
	SELECT EXISTS (
		SELECT 1 FROM users WHERE id = $1
	);`

	err := DB.QueryRow(query, id).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}