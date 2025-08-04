package routes

import (
	"joplin-backend/controllers"

	"github.com/labstack/echo/v4"
)

func AuthRoutes(e *echo.Echo, authController *controllers.AuthController) {
	auth := e.Group("/auth")

	auth.GET("/google/callback", authController.GoogleCallback)
}

func StorageRoutes(g *echo.Group, storageController *controllers.StorageController) {
	g.GET("/notes", storageController.ListNotes)
	g.GET("/note/show", storageController.GetNoteDetail)
	g.POST("/note", storageController.CreateNotes)
	g.POST("/note/update", storageController.UpdateNote)
	g.POST("/note/delete", storageController.DeleteNote)

	g.GET("/folders", storageController.ListFolders)
	g.POST("/folder", storageController.CreateFolder)
	g.POST("/folder/update", storageController.UpdateFolder)
	g.POST("/folder/delete", storageController.DeleteFolder)

	g.GET("/resources", storageController.ListResources)
	g.POST("/resources/upload", storageController.UploadFile)
	g.GET("/resource", storageController.RetrieveResource)
}
