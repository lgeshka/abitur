package handler

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

func Run(addr string, db *sql.DB) {
	r := gin.Default()
	r.Static("/static", "./static")
	r.LoadHTMLGlob("templates/*")
	RunPage(r, db)
	RunTestAsk(r, db)
	r.Run(addr)
}
