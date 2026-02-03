package main

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Book struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Author   string `json:"author"`
	Quantity int    `json:"quantity"`
}

var books = []Book{
	{ID: "1", Title: "1984", Author: "George Orwell", Quantity: 5},
	{ID: "2", Title: "To Kill a Mockingbird", Author: "Harper Lee", Quantity: 3},
	{ID: "3", Title: "The Great Gatsby", Author: "F. Scott Fitzgerald", Quantity: 4},
	{ID: "4", Title: "Moby Dick", Author: "Herman Melville", Quantity: 2},
	{ID: "5", Title: "Pride and Prejudice", Author: "Jane Austen", Quantity: 6},
	{ID: "6", Title: "War and Peace", Author: "Leo Tolstoy", Quantity: 1},
	{ID: "7", Title: "The Catcher in the Rye", Author: "J.D. Salinger", Quantity: 7},
	{ID: "8", Title: "The Hobbit", Author: "J.R.R. Tolkien", Quantity: 8},
	{ID: "9", Title: "Fahrenheit 451", Author: "Ray Bradbury", Quantity: 4},
	{ID: "10", Title: "Jane Eyre", Author: "Charlotte Brontë", Quantity: 5},
}

func getBookByID(id string) (*Book, error) {
	for i, book := range books {
		if book.ID == id {
			return &books[i], nil
		}
	}
	return nil, errors.New("Book not found with id " + id)
}

func checkoutBook(id string) (*Book, error) {
	for i, book := range books {
		if book.ID == id {
			if book.Quantity > 0 {
				books[i].Quantity -= 1
				return &books[i], nil
			} else {
				return nil, errors.New("Sorry, there are no copies left for the book " + book.Title)
			}
		}
	}
	return nil, errors.New("Book not found with id " + id)
}

func getBooks(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, books)
}

func createBook(c *gin.Context) {
	var newBook Book

	if err := c.BindJSON(&newBook); err != nil {
		return
	}
	books = append(books, newBook)
	c.IndentedJSON(http.StatusCreated, newBook.ID)
}

func bookByID(c *gin.Context) {
	id := c.Param("id")
	book, err := getBookByID(id)
	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": err.Error()})
		return
	}
	c.IndentedJSON(http.StatusOK, book)
}

func checkoutBookHandler(c *gin.Context) {
	id := c.Param("id")
	book, err := checkoutBook(id)
	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": err.Error()})
		return
	}
	c.IndentedJSON(http.StatusOK, book)
}

func main() {
	router := gin.Default()
	router.GET("/books", getBooks)
	router.GET("/books/:id", bookByID)
	router.POST("/books", createBook)
	router.PATCH("/books/:id/checkout", checkoutBookHandler)
	log.Fatal(router.Run("localhost:8080"))
}
