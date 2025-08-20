package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
)

type Book struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
}

var b []Book

func main() {
	InitDB()
	defer Db.Close()
	router := gin.Default()
	router.GET("/books", displayBooks)
	router.POST("/books", addBooks)
	router.POST("/user", signup)
	router.Run(":8050")

}
func displayBooks(ctx *gin.Context) {
	statusCode := http.StatusOK
	if len(b) <= 0 {
		statusCode = http.StatusNotFound
	}
	ctx.JSON(statusCode, gin.H{
		"message": b,
		"size":    len(b),
	})
}
func addBooks(ctx *gin.Context) {
	var bookData Book
	err := ctx.BindJSON(&bookData)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	// b = append(b, Book{ID: bookData.ID, Title: bookData.Title, Author: bookData.Author})
	b = append(b, bookData)
	ctx.JSON(http.StatusOK, gin.H{
		"book": bookData,
	})

}
