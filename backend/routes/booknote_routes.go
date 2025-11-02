package routes

import (
	"backend/controllers"

	"github.com/gin-gonic/gin"
)

func BookNoteRoutes(r *gin.Engine) {
	r.GET("/notes", controllers.GetNotes)
	r.POST("/notes", controllers.CreateNote)
	r.PUT("/notes/:id", controllers.UpdateNote)
	r.DELETE("/notes/:id", controllers.DeleteNote)
}
