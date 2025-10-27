package main

import (
	"belajargolangapibook/api"
	"belajargolangapibook/db"
	"log"

	_ "github.com/go-sql-driver/mysql"
	"github.com/labstack/echo/v4"
)

func main() {
	db, err := db.ConnectDB()
	if err != nil {
		log.Fatal("Failed to connect to the database:", err)
	}
	defer db.Close()
	e := echo.New()

	e.GET("/books", api.GetAllBooks)
	e.GET("/books/:id", api.GetBookByID)
	e.POST("/books", api.CreateBook)
	e.DELETE("/books/:id", api.DeleteBook)

	e.Logger.Fatal(e.Start(":8080"))
}
