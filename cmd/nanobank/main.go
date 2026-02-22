package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "modernc.org/sqlite"
)

type Account struct {
	ID        int64
	OwnerName string
	Balance   int64
}

type Transaction struct {
	ID             int64
	FromAccountID  sql.NullInt64
	ToAccountID    sql.NullInt64
	Amount         int64
	IdempotencyKey sql.NullString
	CreatedAt      string
}

func initDB(ctx context.Context, db *sql.DB) error {
	schema, err := os.ReadFile("db/schema.sql")
	if err != nil {
		return fmt.Errorf("read schema: %w", err)
	}

	_, err = db.ExecContext(ctx, string(schema))
	if err != nil {
		return fmt.Errorf("exec schema: %w", err)
	}
	return nil
}

func createAccount(ctx context.Context, db *sql.DB, owner string, balance int64) (int64, error) {
	query := `INSERT INTO accounts (owner_name, balance) VALUES (?, ?) RETURNING id`
	var id int64
	err := db.QueryRowContext(ctx, query, owner, balance).Scan(&id)
	return id, err
}

func getAccount(ctx context.Context, db *sql.DB, id int64) (*Account, error) {
	query := `SELECT id, owner_name, balance FROM accounts WHERE id = ?`
	var acc Account
	err := db.QueryRowContext(ctx, query, id).Scan(&acc.ID, &acc.OwnerName, &acc.Balance)
	if err != nil {
		return nil, err
	}
	return &acc, nil
}

func Transfer(ctx context.Context, db *sql.DB, fromID, toID int64, amount int64, idempotencyKey string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Subtract from User A
	res, err := tx.ExecContext(ctx, "UPDATE accounts SET balance = balance - ? WHERE id = ? AND balance >= ?", amount, fromID, amount)
	if err != nil {
		return fmt.Errorf("subtract error: %w", err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("insufficient funds or account not found")
	}

	// 2. Add to User B
	_, err = tx.ExecContext(ctx, "UPDATE accounts SET balance = balance + ? WHERE id = ?", amount, toID)
	if err != nil {
		return fmt.Errorf("add error: %w", err)
	}

	// Log the receipt with Idempotency Key
	_, err = tx.ExecContext(ctx, "INSERT INTO transactions (from_account_id, to_account_id, amount, idempotency_key) VALUES (?, ?, ?, ?)", fromID, toID, amount, idempotencyKey)
	if err != nil {
		return fmt.Errorf("idempotency check or log error: %w", err)
	}

	// 4. Commit
	return tx.Commit()
}

func main() {
	ctx := context.Background()
	dbFile := "nanobank.db"
	db, err := sql.Open("sqlite", dbFile)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := initDB(ctx, db); err != nil {
		log.Fatalf("Init DB error: %v", err)
	}

	fmt.Println("Successfully connected to Nano-Bank Vault (SQLite)")

	// Idempotency Protection Demo
	id1, _ := createAccount(ctx, db, "User A", 1000)
	id2, _ := createAccount(ctx, db, "User B", 500)
	iKey := "unique-transfer-123"

	fmt.Printf("\nExecuting Transfer with IDEMPOTENCY KEY: %s\n", iKey)
	if err := Transfer(ctx, db, id1, id2, 100, iKey); err != nil {
		fmt.Printf("Transfer 1 failed: %v\n", err)
	} else {
		fmt.Println("Transfer 1: SUCCESS")
	}

	fmt.Printf("\nAttempting DUPLICATE Transfer with SAME KEY: %s\n", iKey)
	if err := Transfer(ctx, db, id1, id2, 100, iKey); err != nil {
		fmt.Printf("Transfer 2 failed: %v (Protected)\n", err)
	} else {
		fmt.Println("Transfer 2: SUCCESS (Unexpected)")
	}

	acc1, _ := getAccount(ctx, db, id1)
	acc2, _ := getAccount(ctx, db, id2)
	fmt.Printf("\nFinal Balances:\n - %s: $%d\n - %s: $%d\n", acc1.OwnerName, acc1.Balance, acc2.OwnerName, acc2.Balance)
}
