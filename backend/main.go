package main

import (
	"backend/config"
	"backend/models"
	"backend/routes"
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

    // ✅ Preflight supaya OPTIONS tidak error
    r.OPTIONS("/*path", func(c *gin.Context) {
        c.Status(200)
    })
    
	// ✅ Auto CORS
    r.Use(cors.New(cors.Config{
        AllowOrigins:     []string{"http://localhost:3000"},
        AllowMethods:     []string{"GET", POST, PUT, DELETE, OPTIONS"},
        AllowHeaders:     []string{"Origin", "Content-Type", Accept"},
        ExposeHeaders:    []string{"Content-Length"},
        AllowCredentials: true,
    }))

	// ✅ Connect DB
	config.ConnectDB()

	// ✅ Auto migrate
	config.DB.AutoMigrate(&models.BookNote{})
	log.Println("✅ Auto migrate selesai")

	// ✅ Routes
	routes.BookNoteRoutes(r)

	// ✅ Run server
	log.Println("✅ Backend listening on :8080")
	r.Run(":8080")
}
