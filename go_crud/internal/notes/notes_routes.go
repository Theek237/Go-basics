package notes

import (
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func RegisterRoutes(r *gin.Engine, db *mongo.Database) {
	// create the repo and handler once at the startup

	repo := NewRepo(db)
	h := NewHandler(repo)

	notesGroup := r.Group("/notes")
	{
		notesGroup.POST("", h.CreateNoteHandler)
		notesGroup.GET("", h.ListHandler)
		notesGroup.GET("/:id", h.GetByIDHandler)
		notesGroup.PUT("/:id", h.UpdateByIDHandler)
		notesGroup.DELETE("/:id", h.DeleteByID)
	}
}
