package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectDB() {
	var err error
	
	// Konfigurasi Database
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "host=localhost port=5432 user=postgres password=admin7841 dbname=kosthub_db sslmode=disable"
	}

	DB, err = sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Gagal koneksi ke database: ", err)
	}

	err = DB.Ping()
	if err != nil {
		log.Fatal("Database tidak merespon: ", err)
	}

	fmt.Println("Berhasil terhubung ke database PostgreSQL!")
	createTables()
}

func createTables() {
	// 1. Tabel Users
	queryUsers := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		username VARCHAR(255) UNIQUE NOT NULL,
		password VARCHAR(255) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	// 2. Tabel Rooms
	queryRooms := `
	CREATE TABLE IF NOT EXISTS rooms (
		id SERIAL PRIMARY KEY,
		room_number VARCHAR(50) UNIQUE NOT NULL,
		price INT NOT NULL,
		status VARCHAR(50) DEFAULT 'tersedia',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	// 3. Tabel Tenants
	queryTenants := `
	CREATE TABLE IF NOT EXISTS tenants (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		phone VARCHAR(50),
		room_id INT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (room_id) REFERENCES rooms(id) ON DELETE CASCADE
	);`

	// 4. Tabel Payments
	queryPayments := `
	CREATE TABLE IF NOT EXISTS payments (
		id SERIAL PRIMARY KEY,
		tenant_id INT NOT NULL,
		amount INT NOT NULL,
		payment_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		status VARCHAR(50) DEFAULT 'lunas',
		FOREIGN KEY (tenant_id) REFERENCES tenants(id) ON DELETE CASCADE
	);`

	tables := []string{queryUsers, queryRooms, queryTenants, queryPayments}
	for _, query := range tables {
		_, err := DB.Exec(query)
		if err != nil {
			log.Fatal("Gagal membuat tabel: ", err)
		}
	}
	
	fmt.Println("Ke-4 Tabel Relasional berhasil disiapkan!")
}