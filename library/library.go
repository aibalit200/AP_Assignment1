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
		return errors.New("book does not exist")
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
		return errors.New("book does not exist")
	}
	if !book.IsBorrowed {
		return errors.New("book is not borrowed")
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
		fmt.Println("\nLibrary Menu: \n1.Add Book; \n2.Borrow Book; \n3.Return Book; \n4.List Available Books; \n0.Exit.")
		var input int
		if _, err := fmt.Scanln(&input); err != nil {
			fmt.Println("Invalid input")
			var clear string
			fmt.Scanln(&clear)
			continue
		}
		var id, title, author string
		switch input {
		case 1:
			fmt.Println("Enter book ID: ")
			if _, err := fmt.Scanln(&id); err != nil {
				fmt.Println("Invalid ID")
				var clear string
				fmt.Scanln(&clear)
				continue
			}
			fmt.Println("Enter book title(without spaces pls): ")
			if _, err := fmt.Scanln(&title); err != nil {
				fmt.Println("Invalid title")
				var clear string
				fmt.Scanln(&clear)
				continue
			}
			fmt.Println("Enter book author(without spaces pls): ")
			if _, err := fmt.Scanln(&author); err != nil {
				fmt.Println("Invalid author")
				var clear string
				fmt.Scanln(&clear)
				continue
			}
			if err := lib.AddBook(Book{id, title, author, false}); err != nil {
				fmt.Println("Error adding book:", err)
			} else {
				fmt.Println("Book added")
			}
		case 2:
			fmt.Println("Enter book ID to borrow: ")
			if _, err := fmt.Scanln(&id); err != nil {
				fmt.Println("Invalid ID")
				var clear string
				fmt.Scanln(&clear)
				continue
			}
			if err := lib.BorrowBook(id); err != nil {
				fmt.Println("Error borrowing book:", err)
			} else {
				fmt.Println("Book borrowed")
			}
		case 3:
			fmt.Println("Enter book ID to return: ")
			if _, err := fmt.Scanln(&id); err != nil {
				fmt.Println("Invalid ID")
				var clear string
				fmt.Scanln(&clear)
				continue
			}
			if err := lib.ReturnBook(id); err != nil {
				fmt.Println("Error returning book:", err)
			} else {
				fmt.Println("Book returned")
			}
		case 4:
			for _, book := range lib.ListAvailableBooks() {
				fmt.Println("ID:", book.ID, "Title:", book.Title, "Author:", book.Author)
			}
		case 0:
			fmt.Println("Exiting...")
			return
		default:
			fmt.Println("Invalid input")
		}
	}
}
