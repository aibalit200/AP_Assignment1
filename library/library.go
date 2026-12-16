package library

import (
	"errors"
	"fmt"
)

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
	availableBooks := []Book{}
	for _, book := range lib.books {
		if !book.IsBorrowed {
			availableBooks = append(availableBooks, book)
		}
	}
	return availableBooks
}

func LibraryMenu() {
	lib := NewLibrary()
	for {
		fmt.Println("/n Library Menu: 1.Add Book; 2.Borrow Book; 3.Return Book; 4.List Available Books; 5.Exit.")

		var input int
		fmt.Scanln(&input)
		var id, title, author string

		switch input {
		case 1:
			fmt.Println("Enter book: ID, title, author: ")
			fmt.Scan(&id, &title, &author)
			if err := lib.AddBook(Book{id, title, author, false}); err != nil {
				fmt.Println("Error adding book:", err)
			} else {
				fmt.Println("Book added")
			}
		case 2:
			fmt.Println("Enter book ID to borrow: ")
			fmt.Scan(&id)
			if err := lib.BorrowBook(id); err != nil {
				fmt.Println("Error borrowing book:", err)
			} else {
				fmt.Println("Book borrowed")
			}
		case 3:
			fmt.Println("Enter book ID to return: ")
			fmt.Scan(&id)
			if err := lib.ReturnBook(id); err != nil {
				fmt.Println("Error returning book:", err)
			} else {
				fmt.Println("Book returned")
			}
		case 4:
			for _, book := range lib.ListAvailableBooks() {
				fmt.Println(book.ID, book.Title, "by", book.Author, "is borrowed:", book.IsBorrowed)
			}
		case 5:
			fmt.Println("Exiting...")
			return
		default:
			fmt.Println("Invalid input")
		}
	}
}
