package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "nanobank.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx := context.Background()

	// Initial check
	var balA, balB int64
	db.QueryRow("SELECT balance FROM accounts WHERE id = 1").Scan(&balA)
	db.QueryRow("SELECT balance FROM accounts WHERE id = 2").Scan(&balB)
	fmt.Printf("Before Failure: Acc 1: $%d, Acc 2: $%d\n", balA, balB)

	fmt.Println("\nExecuting Transfer with SIMULATED CRASH mid-way...")

	err = func() (err error) {
		tx, _ := db.BeginTx(ctx, nil)
		defer tx.Rollback() // This should save us on panic/error

		// 1. Subtract
		_, err = tx.Exec("UPDATE accounts SET balance = balance - 100 WHERE id = 1")
		if err != nil {
			return err
		}

		// Simulate Failure
		fmt.Println("INTERRUPTING TRANSACTION...")
		return fmt.Errorf("simulated_failure")
	}()

	if err != nil {
		fmt.Printf("Transaction failed as expected: %v\n", err)
	}

	// Final check - balance should be identical to 'Before'
	db.QueryRow("SELECT balance FROM accounts WHERE id = 1").Scan(&balA)
	db.QueryRow("SELECT balance FROM accounts WHERE id = 2").Scan(&balB)
	fmt.Printf("\nAfter Failure (ACID Check): Acc 1: $%d, Acc 2: $%d\n", balA, balB)

	if balA == 900 {
		fmt.Println("RESULT: FAIL - Money was lost!")
	} else {
		fmt.Println("RESULT: PASS - Atomicity intact. No money was lost.")
	}
}
