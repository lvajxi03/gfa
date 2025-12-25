package main

import (
	"github.com/gin-gonic/gin"
	"github.com/lvajxi03/gfa/handlers"
)

func main() {
	router := gin.Default()
	router.LoadHTMLGlob("templates/*")
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
	router.GET("/", handlers.MainRoute)
	router.Run() // listens on 0.0.0.0:8080 by default
}
