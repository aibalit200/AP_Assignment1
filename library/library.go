package library

import "errors"

type Book struct {
	ID         int
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	books map[int]Book
}

func NewLibrary() *Library {
	return &Library{
		books: make(map[int]Book),
	}
}

func (lib *Library) AddBook(book Book) error {
	if _, exists := lib.books[book.ID]; exists {
		return errors.New("book already exists")
	}
	lib.books[book.ID] = book
	return nil
}
