package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	_ "github.com/glebarez/go-sqlite"
)

const dbPath = "/data/domains.db"

func main() {
	// Ensure data directory exists
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		log.Fatalf("Failed to create data directory: %v", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	if err := initDB(db); err != nil {
		log.Fatalf("Failed to init database: %v", err)
	}

	// Parse commands
	if len(os.Args) < 2 {
		runServer(db)
		return
	}

	switch os.Args[1] {
	case "server":
		runServer(db)
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Usage: ask-service add <domain>")
			os.Exit(1)
		}
		addDomain(db, os.Args[2])
	case "list":
		listDomains(db)
	default:
		runServer(db)
	}
}

func initDB(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS domains (
		domain TEXT PRIMARY KEY,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`)
	return err
}

func runServer(db *sql.DB) {
	// Caddy's 'ask' endpoint
	http.HandleFunc("/check", func(w http.ResponseWriter, r *http.Request) {
		domain := r.URL.Query().Get("domain")
		if domain == "" {
			http.Error(w, "Missing domain parameter", http.StatusBadRequest)
			return
		}

		var exists int
		err := db.QueryRow("SELECT 1 FROM domains WHERE domain = ?", domain).Scan(&exists)
		if err == sql.ErrNoRows {
			// Caddy expects a non-2xx status code to deny issuance
			log.Printf("Denied: %s", domain)
			http.Error(w, "Domain not allowed", http.StatusForbidden)
			return
		} else if err != nil {
			log.Printf("Database error checking %s: %v", domain, err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		log.Printf("Allowed: %s", domain)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	log.Println("Starting Auth Guard on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}

func addDomain(db *sql.DB, domain string) {
	_, err := db.Exec("INSERT OR IGNORE INTO domains (domain) VALUES (?)", domain)
	if err != nil {
		log.Fatalf("Failed to add domain: %v", err)
	}
	fmt.Printf("Domain '%s' added to allowlist.\n", domain)
}

func listDomains(db *sql.DB) {
	rows, err := db.Query("SELECT domain, created_at FROM domains ORDER BY created_at DESC")
	if err != nil {
		log.Fatalf("Failed to list domains: %v", err)
	}
	defer rows.Close()

	fmt.Println("Allowed Domains:")
	for rows.Next() {
		var domain, createdAt string
		if err := rows.Scan(&domain, &createdAt); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("- %s (%s)\n", domain, createdAt)
	}
}
