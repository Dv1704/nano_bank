package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "nanobank.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// ctx := context.Background()

	fmt.Println("Seeding 1,000,000 accounts... (this might take a few seconds)")

	start := time.Now()
	tx, err := db.Begin()
	if err != nil {
		log.Fatal(err)
	}

	stmt, err := tx.Prepare("INSERT INTO accounts (owner_name, balance) VALUES (?, ?)")
	if err != nil {
		log.Fatal(err)
	}
	defer stmt.Close()

	for i := 0; i < 1000000; i++ {
		_, err = stmt.Exec(fmt.Sprintf("User-%d", i), 1000)
		if err != nil {
			log.Fatal(err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Seeded 1,000,000 accounts in %v\n", time.Since(start))

	// Search by ID (B-Tree Index)
	fmt.Println("\n--- Search by ID (B-Tree Index) ---")
	var id int64 = 500000
	var name string

	start = time.Now()
	err = db.QueryRow("SELECT owner_name FROM accounts WHERE id = ?", id).Scan(&name)
	fmt.Printf("Found %s (ID %d) in %v\n", name, id, time.Since(start))

	// Search by Name (Linear Search)
	fmt.Println("\n--- Search by Name (Linear Search) ---")
	targetName := "User-999999"

	start = time.Now()
	err = db.QueryRow("SELECT id FROM accounts WHERE owner_name = ?", targetName).Scan(&id)
	fmt.Printf("Found %s (ID %d) in %v\n", targetName, id, time.Since(start))

	// Query Plan Analysis
	fmt.Println("\n--- EXPLAIN QUERY PLAN ---")
	rows, _ := db.Query("EXPLAIN QUERY PLAN SELECT owner_name FROM accounts WHERE id = 500000")
	printExplain(rows)

	rows, _ = db.Query("EXPLAIN QUERY PLAN SELECT id FROM accounts WHERE owner_name = 'User-999999'")
	printExplain(rows)
}

func printExplain(rows *sql.Rows) {
	defer rows.Close()
	for rows.Next() {
		var id, parent, notused int
		var detail string
		rows.Scan(&id, &parent, &notused, &detail)
		fmt.Printf("PLAN: %s\n", detail)
	}
}
