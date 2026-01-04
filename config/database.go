package config

import (
	"database/sql"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func ConnectDB() {
	dsn := "root@tcp(127.0.0.1:3306)/go_products?parseTime=true"

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}

	// cek koneksi beneran
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	log.Println("database connected!")
	DB = db
}
