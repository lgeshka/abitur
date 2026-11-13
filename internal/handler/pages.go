package handler

import (
	"database/sql"
	"site/internal/storage"

	"github.com/gin-gonic/gin"
)

func RunPage(r *gin.Engine, db *sql.DB) {
	r.LoadHTMLGlob("templates/*")
	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "main.html", nil)
	})
	r.GET("/table", func(c *gin.Context) {
		c.HTML(200, "table.html", nil)
	})

	r.GET("/map", func(c *gin.Context) {
		c.HTML(200, "map.html", nil)
	})

	r.GET("/list_of_university", func(c *gin.Context) {
		c.HTML(200, "list_of_university.html", nil)
	})

	r.GET("/list_of_specialities", func(c *gin.Context) {
		specialities, err := storage.GetAllSpecialities(db)
		if err != nil {
			c.String(500, "Ошибка БД: %v", err)
			return
		}
		c.HTML(200, "list_of_specialities.html", gin.H{
			"specialities": specialities,
		})
	})

	r.GET("/support", func(c *gin.Context) {
		c.HTML(200, "support.html", nil)
	})

	r.GET("/test_ask", func(c *gin.Context) {
		text, _ := storage.TestText(db)
		c.HTML(200, "test_ask.html", gin.H{
			"db_text": text,
		})
	})

	r.GET("/test_request", func(c *gin.Context) {
		c.HTML(200, "test_request.html", nil)
	})

	r.GET("/group_of_specialities", func(c *gin.Context) {
		groups, err := storage.GetAllGroups(db)
		if err != nil {
			c.String(500, "Ошибка БД: %v", err)
			return
		}
		c.HTML(200, "group_of_specialities.html", gin.H{
			"groups": groups,
		})
	})
}
