package models

type AddBookRequest struct {
	Title          string `json:"title"`
	Author         string `json:"author"`
	Genre          string `json:"genre"`
	Description    string `json:"description"`
	Published_Year int    `json:"published_year"`
	Insale         int    `json:"insale"`
}

type Book struct {
	Id             int    `json:"id"`
	Title          string `json:"title"`
	Author         string `json:"author"`
	Genre          string `json:"genre"`
	Description    string `json:"description"`
	Published_Year int    `json:"published_year"`
	Insale         int    `json:"insale"`
}

type Booksall struct {
	Id     int    `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Genre  string `json:"genre"`
}

type AllBooks struct {
	Books []Booksall
}

type OrderBooks struct {
	Title    string `json:"title"`
	Quantity int    `json:"quantity"`
}

type BorrowBooks struct {
	BookId      int    `json:"bookid"`
	Borrowed_at string `json:"borrowed_at"`
	Return_date string `json:"return_date"`
}

type Stats struct {
	AllAvailableBooks int `json:"available_books"`
	AllBorrowedBooks  int `json:"borrowed_books"`
	AllSoldBooks      int `json:"sold_books"`
}
