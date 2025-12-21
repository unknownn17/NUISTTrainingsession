package router

import (
	"day1/internal/api/handler"
	"fmt"
	"log"
	"net/http"
)

func Router() {
	r := http.NewServeMux()
	handler := handler.NewHandler()

	r.HandleFunc("POST /books/add", func(w http.ResponseWriter, r *http.Request) {
		handler.AddBook(w, r)
	})
	r.HandleFunc("GET /books", func(w http.ResponseWriter, r *http.Request) {
		handler.GetAllBooks(w, r)
	})
	r.HandleFunc("GET /books/{id}", func(w http.ResponseWriter, r *http.Request) {
		handler.GetBookbyID(w, r)
	})
	r.HandleFunc("PATCH /books/update/{id}", func(w http.ResponseWriter, r *http.Request) {
		handler.UpdateBook(w, r)
	})
	r.HandleFunc("DELETE /books/delete/{id}", func(w http.ResponseWriter, r *http.Request) {
		handler.DeleteBook(w, r)
	})

	r.HandleFunc("POST /books/order/{id}", func(w http.ResponseWriter, r *http.Request) {
		handler.OrdersBook(w, r)
	})

	r.HandleFunc("POST /books/borrow/{id}", func(w http.ResponseWriter, r *http.Request) {
		handler.BorrowBooks(w, r)
	})
	r.HandleFunc("POST /books/return/{borrowid}", func(w http.ResponseWriter, r *http.Request) {
		handler.ReturnBook(w, r)
	})

	r.HandleFunc("GET /books/stats", func(w http.ResponseWriter, r *http.Request) {
		handler.Stats(w, r)
	})

	fmt.Println("Server is listening on port 8000")
	log.Fatal(http.ListenAndServe(":4040", nil))
}
