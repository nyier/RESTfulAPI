package main

import (
	"github.com/gin-gonic/gin"
	"github.com/nyier/RESTfulAPI/controllers"
	"github.com/nyier/RESTfulAPI/database"
)

func main() {
	router := gin.Default()

	database.Connect()

	router.GET("/books", controllers.GetBooks)
	router.GET("/books/:id", controllers.GetBookByID)
	router.POST("/books", controllers.CreateBook)
	router.PUT("/books/:id", controllers.UpdateBook)
	router.DELETE("/books/:id", controllers.DeleteBook)

	router.Run(":8010")

}
