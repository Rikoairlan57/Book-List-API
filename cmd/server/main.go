package main

import (
	"book_list/database"
	"book_list/handlers"
	"book_list/middlewares"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
    database.InitDB()

    r := mux.NewRouter()


    r.Use(middlewares.CorsMiddleware)

 
    r.HandleFunc("/books", handlers.GetBooks).Methods("GET")
    r.HandleFunc("/books/{id}", handlers.GetBook).Methods("GET")
    r.HandleFunc("/books", handlers.CreateBook).Methods("POST")
    r.HandleFunc("/books/{id}", handlers.UpdateBook).Methods("PUT")
    r.HandleFunc("/books/{id}", handlers.DeleteBook).Methods("DELETE")


    r.PathPrefix("/uploads/").Handler(http.StripPrefix("/uploads/", http.FileServer(http.Dir("./uploads"))))

    log.Println("🚀 Server running at http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", r))
}
