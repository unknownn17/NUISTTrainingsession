package handler

import (
	"day1/internal/models"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

type Handler struct {
	BookInfo      map[int]models.Book
	Books         map[int]models.Booksall
	Orders        map[int]models.OrderBooks
	BorrowedBooks map[int]models.BorrowBooks
	Id            int
	Orderid       int
	Borrow_id     int
}

func NewHandler() *Handler {
	book := make(map[int]models.Book, 0)
	books := make(map[int]models.Booksall, 0)
	orders := make(map[int]models.OrderBooks, 0)
	borrowbooks := make(map[int]models.BorrowBooks, 0)
	id := 1
	orderid := 1
	borrowbooksid := 1

	return &Handler{BookInfo: book, Books: books, Id: id, Orders: orders, Orderid: orderid, BorrowedBooks: borrowbooks, Borrow_id: borrowbooksid}
}

func (u *Handler) AddBook(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	req := models.AddBookRequest{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		fmt.Println("There is an error while reading request")
	}
	book := models.Book{
		Id:             u.Id,
		Title:          req.Title,
		Author:         req.Author,
		Genre:          req.Genre,
		Description:    req.Description,
		Published_Year: req.Published_Year,
		Insale:         req.Insale,
	}
	newbook := models.Booksall{
		Id:     u.Id,
		Title:  book.Title,
		Author: book.Author,
		Genre:  book.Genre,
	}
	u.BookInfo[u.Id] = book
	u.Books[u.Id] = newbook
	u.Id++
	fmt.Println("New Book is saved")
	json.NewEncoder(w).Encode(book)
}

func (u *Handler) GetAllBooks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	books := []models.Booksall{}
	for _, value := range u.Books {
		books = append(books, value)
	}
	json.NewEncoder(w).Encode(books)
}

func (u *Handler) GetBookbyID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	bookid := r.PathValue("id")
	id, err := strconv.Atoi(bookid)
	if err != nil {
		fmt.Println("Error occured during converting id")
	}
	book := u.BookInfo[id]
	json.NewEncoder(w).Encode(book)
}

func (u *Handler) UpdateBook(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	bookid := r.PathValue("id")
	id, err := strconv.Atoi(bookid)
	if err != nil {
		fmt.Println("Error occured during converting id")
	}
	req := models.Book{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		fmt.Println("There is an error while reading request")
	}
	newbook := u.BookInfo[id]
	if req.Title != "" {
		newbook.Title = req.Title
	}
	if req.Author != "" {
		newbook.Author = req.Author
	}
	if req.Genre != "" {
		newbook.Genre = req.Genre
	}
	if req.Description != "" {
		newbook.Description = req.Description
	}
	if req.Published_Year != 0 {
		newbook.Published_Year = req.Published_Year
	}
	if req.Insale != 0 {
		newbook.Insale = req.Insale
	}
	u.BookInfo[id] = newbook
	json.NewEncoder(w).Encode(newbook)
}

func (u *Handler) DeleteBook(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	bookid := r.PathValue("id")
	id, err := strconv.Atoi(bookid)
	if err != nil {
		fmt.Println("Error occured during converting id")
	}
	delete(u.BookInfo, id)
	delete(u.Books, id)
	json.NewEncoder(w).Encode("Book is deleted successfully")
}

func (u *Handler) OrdersBook(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	bookid := r.PathValue("id")
	id, err := strconv.Atoi(bookid)
	if err != nil {
		fmt.Println("Error while converting id into int")
	}
	req := models.OrderBooks{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		fmt.Println("Error occured while decoding request body")
	}
	book := u.BookInfo[id]
	book.Insale = book.Insale - req.Quantity
	u.BookInfo[id] = book
	u.Orders[u.Orderid] = req
	u.Orderid++
	json.NewEncoder(w).Encode("Order is completed successfully!")
}

func (u *Handler) BorrowBooks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Conteny-Type", "application/json")
	id := r.PathValue("id")
	bookid, err := strconv.Atoi(id)
	if err != nil {
		fmt.Println("str to int convertion error!")
	}
	book := u.BookInfo[bookid]

	if book.Insale == 0 {
		json.NewEncoder(w).Encode("This book isn't available for now")
	} else {
		newreq := models.BorrowBooks{
			BookId:      bookid,
			Borrowed_at: time.Now().GoString(),
			Return_date: time.Now().Add(time.Hour * 124).GoString(),
		}
		u.BorrowedBooks[u.Borrow_id] = newreq
		u.Borrow_id++
		book := u.BookInfo[book.Id]
		book.Insale = book.Insale - 1
		u.BookInfo[bookid] = book
		json.NewEncoder(w).Encode(newreq)
	}
}

func (u *Handler) ReturnBook(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	borrowid := r.PathValue("borrowid")
	id, err := strconv.Atoi(borrowid)
	if err != nil {
		fmt.Printf("Error occured %v", err)
	}
	borrowed := u.BorrowedBooks[id]
	book := u.BookInfo[borrowed.BookId]
	book.Insale++

	if borrowed.Return_date == time.Now().GoString() {
		json.NewEncoder(w).Encode("Book is returned successfully")
		delete(u.BorrowedBooks, id)
	}
	if borrowed.Return_date != time.Now().GoString() {
		json.NewEncoder(w).Encode("You have missed Returning Day of the book!")
	}
}

func (u *Handler) Stats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	availablebooks := 0
	borrowedbooks := 0
	soldbooks := 0

	for _, v := range u.BookInfo {
		availablebooks += v.Insale
	}
	for _, _ = range u.BorrowedBooks {
		borrowedbooks++
	}
	for _, v := range u.Orders {
		soldbooks += v.Quantity
	}
	stats := models.Stats{
		AllAvailableBooks: availablebooks,
		AllBorrowedBooks:  borrowedbooks,
		AllSoldBooks:      soldbooks,
	}
	json.NewEncoder(w).Encode(stats)
}
