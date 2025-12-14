package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"github.com/JuanTobonV/book_system_golang/internal/service"
	"github.com/JuanTobonV/book_system_golang/internal/store"
	"github.com/JuanTobonV/book_system_golang/internal/transport"
	_ "github.com/mattn/go-sqlite3"
)


func main() {
	//Conectar a SQLlite

	db, err := sql.Open("sqlite3", "./books.db")

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	//Crear table si no existe

	q := `CREATE TABLE IF NOT EXISTS books (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			author TEXT NOT NULL
		)
	`

	if _, err := db.Exec(q); err != nil {
		log.Fatal(err.Error())
	}


	//inyectar nuestras dependencias

	bookStore := store.New(db)
	bookService := service.New(bookStore)
	bookHandler := transport.New(bookService)

	//configurar las rutas

	http.HandleFunc("/books", bookHandler.HandleBooks)
	http.HandleFunc("/books/", bookHandler.HandlerBookById)

	fmt.Println("holaa")

	//Empezar y escuchar al servidor

	log.Fatal(http.ListenAndServe(":8080", nil))
}
