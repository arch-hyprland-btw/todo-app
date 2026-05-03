package main

import(
	"net/http"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.LoadHTMLGlob("public/*.html")

	router.POST("new-todo", func(c *gin.Context) {
		title := c.PostForm("title")
		contents := c.PostForm("contents")

		c.JSON(http.StatusCreated, gin.H{
			"title": title,
			"contents": contents,
		})
	})

	router.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{})
	})

	router.Run(":9090")
}
