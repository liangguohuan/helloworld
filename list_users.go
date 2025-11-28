package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

const (
	dsn = "postgres://root:12345678@127.0.0.1:5432/laravel?sslmode=disable"
)

func main() {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	rows, err := db.Query("SELECT id, email, password FROM users LIMIT 5")
	if err != nil {
		log.Fatalf("Failed to query users: %v", err)
	}
	defer rows.Close()

	fmt.Println("Users found:")
	for rows.Next() {
		var id int
		var email, password string
		if err := rows.Scan(&id, &email, &password); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("ID: %d, Email: %s, PasswordHash: %s\n", id, email, password)
	}
}
