package db

import (
	"database/sql"
	"fmt"
)

func ConnectDB() (*sql.DB, error) {
	db, err := sql.Open("mysql", "root:password@tcp(localhost:3306)/books")
	if err != nil {
		return nil, err
	}
	fmt.Println("Connected to the database successfully")
	return db, nil
}
