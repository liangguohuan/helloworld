package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

const (
	// Database connection string from config.yaml
	dsn = "postgres://root:12345678@127.0.0.1:5432/laravel?sslmode=disable"
)

func main() {
	// Connect to database
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	fmt.Println("Connected to database")

	// Rules to insert
	// ptype, v0, v1, v2, v3, v4, v5
	rules := [][]string{
		// Role assignment: user 15 is admin
		{"g", "15", "admin", "", "", "", ""},
		// Role assignment: user 5 is admin (for testing)
		{"g", "5", "admin", "", "", "", ""},
		// Policy: admin can access all user APIs
		{"p", "admin", "/api.user.v1.User/*", "*", "", "", ""},
		// Policy: admin can access all company APIs
		{"p", "admin", "/api.user.v1.Company/*", "*", "", "", ""},
		// Policy: admin can access all permission APIs
		{"p", "admin", "/api.user.v1.Permission/*", "*", "", "", ""},
	}

	// Insert rules
	for _, rule := range rules {
		query := `
			INSERT INTO casbin_rules (ptype, v0, v1, v2, v3, v4, v5)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
		`
		_, err := db.Exec(query, rule[0], rule[1], rule[2], rule[3], rule[4], rule[5], rule[6])
		if err != nil {
			fmt.Printf("Failed to insert rule %v: %v\n", rule, err)
		} else {
			fmt.Printf("Inserted rule: %v\n", rule)
		}
	}

	fmt.Println("Done!")
}
