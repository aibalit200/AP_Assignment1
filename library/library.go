package library

import "errors"

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	books map[string]Book
}

func NewLibrary() *Library {
	return &Library{
		books: make(map[string]Book),
	}
}

func (lib *Library) AddBook(book Book) error {
	if _, exists := lib.books[book.ID]; exists {
		return errors.New("book already exists")
	}
	lib.books[book.ID] = book
	return nil
}

func (lib *Library) BorrowBook(id string) error {
	book, exists := lib.books[id]
	if !exists {
		return errors.New("book doesnt exists")
	}
	if book.IsBorrowed {
		return errors.New("book is already borrowed")
	}
	book.IsBorrowed = true
	lib.books[id] = book
	return nil
}

func (lib *Library) ReturnBook(id string) error {
	book, exists := lib.books[id]
	if !exists {
		return errors.New("book doesnt exists")
	}
	if !book.IsBorrowed {
		return errors.New("book isnt borrowed")
	}
	book.IsBorrowed = false
	lib.books[id] = book
	return nil
}

func (lib *Library) ListAvailableBooks() []Book {
	availableBooks := []Book
	for _, book := range lib.books {
		if !book.IsBorrowed {
			availableBooks = append(availableBooks, book)
		}
	}
	return availableBooks
}
