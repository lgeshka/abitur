package handler

import (
	"database/sql"
	"site/internal/storage"
	"site/internal/usecase"
	"strconv"

	"github.com/gin-gonic/gin"
)

func RunTestAsk(r *gin.Engine, db *sql.DB) {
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
	r.GET("/dig", func(c *gin.Context) {
		numStr := c.Query("num")
		result, err := usecase.Dig(numStr)
		if err != nil {
			return
		}
		c.JSON(200, gin.H{"result": result})
	})
	r.GET("/sqrt", func(c *gin.Context) {
		numStr := c.Query("num")
		result, err := usecase.Sqrt(numStr)
		if err != nil {
			return
		}
		c.JSON(200, gin.H{"result": result})
	})
	r.GET("/test-db", func(c *gin.Context) {
		text, _ := storage.TestText(db)
		c.JSON(200, gin.H{"text": text})
	})
	r.GET("/find-by-id", func(c *gin.Context) {
		var text string
		idStr := c.Query("id")
		if idStr != "" {
			id, err := strconv.Atoi(idStr)
			if err == nil {
				text, _ = storage.GetItem(db, id)
			}
		}
		c.HTML(200, "test_request.html", gin.H{"text": text, "id": idStr})
	})
}
