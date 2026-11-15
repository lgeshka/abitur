package handler

import (
	"database/sql"
	"site/internal/storage"
	"strconv"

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
		coordinates, err := storage.GetAllCoordinates(db)
		if err != nil {
			c.String(500, "Ошибка БД: %v", err)
			return
		}
		c.HTML(200, "map.html", gin.H{
			"coordinates": coordinates,
		})
	})

	r.GET("/list_of_university", func(c *gin.Context) {
		searchQuery := c.Query("search")

		vuzs, err := storage.GetAllVuzs(db, searchQuery)
		if err != nil {
			c.String(500, "Ошибка БД: %v", err)
			return
		}

		c.HTML(200, "list_of_university.html", gin.H{
			"vuzs":        vuzs,
			"searchQuery": searchQuery,
		})
	})

	r.GET("/list_of_specialities", func(c *gin.Context) {
		searchQuery := c.Query("search")
		groupId := c.Query("group")
		levelId := c.Query("level")

		groups, err1 := storage.GetAllGroups(db)
		levels, err2 := storage.GetAllLevels(db)
		specialities, err3 := storage.GetAllSpecialities(db, searchQuery, groupId, levelId)

		if err1 != nil || err2 != nil || err3 != nil {
			c.String(500, "Ошибка БД: %v | %v | %v", err1, err2, err3)
			return
		}

		groupStrMap := make(map[int]string)
		for _, g := range groups {
			groupStrMap[g.ID] = strconv.Itoa(g.ID)
		}

		levelStrMap := make(map[int]string)
		for _, l := range levels {
			levelStrMap[l.ID] = strconv.Itoa(l.ID)
		}

		c.HTML(200, "list_of_specialities.html", gin.H{
			"specialities":  specialities,
			"searchQuery":   searchQuery,
			"groups":        groups,
			"levels":        levels,
			"groupStrMap":   groupStrMap,
			"levelStrMap":   levelStrMap,
			"selectedGroup": groupId,
			"selectedLevel": levelId,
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

	r.GET("/api/vuzs-search", func(c *gin.Context) {
		searchQuery := c.Query("search")
		vuzs, err := storage.GetAllVuzs(db, searchQuery)
		if err != nil {
			c.String(500, "Ошибка БД: %v", err)
			return
		}
		c.HTML(200, "vuzs_rows.html", gin.H{
			"vuzs": vuzs,
		})
	})

	r.GET("/api/specialities-search", func(c *gin.Context) {
		searchQuery := c.Query("search")
		groupId := c.Query("group")
		levelId := c.Query("level")

		specialities, err := storage.GetAllSpecialities(db, searchQuery, groupId, levelId)
		if err != nil {
			c.String(500, "Ошибка БД: %v", err)
			return
		}

		c.HTML(200, "specialities_rows.html", gin.H{
			"specialities": specialities,
		})
	})

	r.GET("/vuz/:id", func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.String(400, "Неверный ID вуза")
			return
		}

		vuz, err := storage.GetVuzByID(db, id)
		if err != nil {
			c.String(404, "Вуз не найден")
			return
		}

		c.HTML(200, "vuz.html", gin.H{
			"vuz": vuz,
		})
	})
}
