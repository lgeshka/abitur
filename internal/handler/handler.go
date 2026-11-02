package handler

import (
	"database/sql"
	"site/internal/storage"
	"site/internal/usecase"

	"github.com/gin-gonic/gin"
)

func Run(addr string, db *sql.DB) {
	r := gin.Default()
	r.LoadHTMLGlob("templates/index.html")
	r.GET("/", func(c *gin.Context) {
		text, _ := storage.TestText(db)
		c.HTML(200, "index.html", gin.H{"db_text": text})
	})
	r.GET("/summary", func(c *gin.Context) {
		numStr := c.Query("num")
		result, err := usecase.Sum(numStr)
		if err != nil {
			return
		}
		c.JSON(200, gin.H{"result": result})

	})
	r.GET("/square", func(c *gin.Context) {
		numStr := c.Query("num")
		result, err := usecase.Square(numStr)
		if err != nil {
			return
		}
		c.JSON(200, gin.H{"result": result})
	})
	r.Run(addr)
	r.GET("/test-db", func(c *gin.Context) {
		text, _ := storage.TestText(db)
		c.JSON(200, gin.H{"text": text})
	})
	r.Run(addr)
}
