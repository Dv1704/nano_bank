# Nano-Bank 🏦

A high-performance, crash-proof fintech backend demonstration boat on Go and SQLite. This project implements a robust "Vault" architecture focused on data integrity, atomicity, and efficient B-Tree indexing.

## 🚀 Overview

Nano-Bank is designed to demonstrate how modern databases handle high-stakes financial transactions. It features a complete implementation of the "Ledger Rule," ensuring that every move of money is recorded and immutable.

## 🏗️ Architecture

- **Data Modeling**: Unique identities for Accounts and Transactions using Primary Key B-Trees.
- **ACID Logic**: Atomic transfers using SQL transactions (`BEGIN`, `COMMIT`, `ROLLBACK`).
- **Idempotency**: "Double-Tap" protection using unique idempotency keys to prevent duplicate transfers.
- **Stress Tested**: Performance benchmarks with 1,000,000 accounts.

## 📁 Project Structure

```text
Nano-Bank/
├── cmd/
│   ├── nanobank/       # Main entry point and CRUD demonstration
│   ├── stress/         # 1,000,000 account seeder and B-Tree benchmark
│   └── acid_check/     # ACID failure and recovery simulation
├── db/
│   └── schema.sql      # Database schema (Accounts & Transactions)
├── nanobank.db         # SQLite database file
└── README.md           # You are here
```

## 🛠️ Getting Started

### Prerequisites
- Go 1.24+

### Installation
```bash
go mod tidy
```

### Running the Vault Demo
```bash
go run cmd/nanobank/main.go
```

### Running the 1M Stress Test
```bash
go run cmd/stress/main.go
```

### Running the ACID Integrity Check
```bash
go run cmd/acid_check/main.go
```

## 📊 Performance Benchmark (1M Accounts)

| Operation | Time | Complexity | Speedup |
|-----------|------|------------|---------|
| **Search by ID (B-Tree)** | **~140 µs** | O(log N) | **~4,500x** |
| **Search by Name (Linear)** | **~640 ms** | O(N) | Baseline |

## 🛡️ ACID Verification
The `acid_check` tool simulates a power failure mid-transaction. Because of SQLite's atomic commit properties and our robust Go implementation, no money is ever "lost" or "created" during a crash.
