package main

import(
	"net/http"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.POST("new-todo", func(c *gin.Context) {
		title := c.PostForm("title")
		contents := c.PostForm("contents")

		c.JSON(http.StatusCreated, gin.H{
			"title": title,
			"contents": contents,
		})
	})

	router.Run(":9090")
}
