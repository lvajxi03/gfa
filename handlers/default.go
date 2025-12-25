package handlers

import "github.com/gin-gonic/gin"

func MainRoute(c *gin.Context) {
	c.HTML(200, "main.html", gin.H{
		"title": "Hi, how are you?",
	})
}
