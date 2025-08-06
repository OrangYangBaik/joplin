package controllers

import (
	"fmt"
	"joplin-backend/dtos"
	"joplin-backend/models"
	"joplin-backend/services"
	"net/http"

	"github.com/labstack/echo/v4"
)

type StorageController struct {
	Svc *services.StorageService
}

func NewStorageController(svc *services.StorageService) *StorageController {
	return &StorageController{Svc: svc}
}

// Notes =======================

func (c *StorageController) GetNoteDetail(ctx echo.Context) error {
	folderID := ctx.Get("folder_id").(string)

	var noteReq models.Note
	if err := ctx.Bind(&noteReq); err != nil {
		ctx.Logger().Error("Error:", err)
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to get note",
			Error:   err.Error(),
		})
	}

	noteWithResources, err := c.Svc.GetNoteDetailWithResources(folderID, noteReq)
	if err != nil {
		ctx.Logger().Error("Error:", err)
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to get note",
			Error:   err.Error(),
		})
	}

	return ctx.JSON(http.StatusOK, dtos.Response{
		Data:    noteWithResources,
		Message: "Note detail with attachments fetched successfully",
		Error:   nil,
	})
}

func (c *StorageController) ListNotes(ctx echo.Context) error {
	folderID := ctx.Get("folder_id").(string)

	notes, err := c.Svc.ListNotes(folderID)
	if err != nil {
		ctx.Logger().Error("Error:", err)
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to get notes list",
			Error:   err.Error(),
		})
	}
	return ctx.JSON(http.StatusOK, dtos.Response{
		Data:    notes,
		Message: "Notes list fetched successfully",
		Error:   nil,
	})
}

func (c *StorageController) CreateNotes(ctx echo.Context) error {
	folderID := ctx.Get("folder_id").(string)
	if folderID == "" {
		ctx.Logger().Error("Error:", "Folder id is required")
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to create note",
			Error:   "Folder id is required",
		})
	}

	form, err := ctx.MultipartForm()
	if err != nil {
		ctx.Logger().Error("Error:", err)
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to get file input",
			Error:   err.Error(),
		})
	}

	var input models.CreateNoteInput
	if titles, ok := form.Value["title"]; ok && len(titles) > 0 {
		input.Title = titles[0]
	}
	if bodies, ok := form.Value["body"]; ok && len(bodies) > 0 {
		input.Body = bodies[0]
	}
	if parentIDs, ok := form.Value["parent_id"]; ok && len(parentIDs) > 0 {
		input.ParentID = parentIDs[0]
	}

	var FolderTree string
	if folderTrees, ok := form.Value["folder_tree"]; ok && len(folderTrees) > 0 {
		FolderTree = folderTrees[0]
	}

	files := form.File["attachments"]
	err = c.Svc.CreateNote(folderID, input, files, FolderTree)
	if err != nil {
		ctx.Logger().Error("Error:", err)
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to created note",
			Error:   err.Error(),
		})
	}
	return ctx.JSON(http.StatusOK, dtos.Response{
		Data:    nil,
		Message: "Note created successfully",
		Error:   nil,
	})
}

func (c *StorageController) UpdateNote(ctx echo.Context) error {
	folderID := ctx.Get("folder_id").(string)

	if folderID == "" {
		ctx.Logger().Error("Error:", "Folder id is required")
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to create note",
			Error:   "Folder id is required",
		})
	}

	var note models.SingleNote
	if err := ctx.Bind(&note); err != nil {
		ctx.Logger().Error("Error:", err)
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to update note",
			Error:   err.Error(),
		})
	}

	err := c.Svc.UpdateNote(folderID, note)
	if err != nil {
		ctx.Logger().Error("Error:", err)
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to update note",
			Error:   err.Error(),
		})
	}
	return ctx.JSON(http.StatusOK, dtos.Response{
		Data:    nil,
		Message: "Note updated successfully",
		Error:   nil,
	})
}

func (c *StorageController) DeleteNote(ctx echo.Context) error {
	folderID := ctx.Get("folder_id").(string)

	if folderID == "" {
		ctx.Logger().Error("Error:", "Folder id is required")
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to create note",
			Error:   "Folder id is required",
		})
	}

	noteID := ctx.QueryParam("note_id")

	if noteID == "" {
		ctx.Logger().Error("Error:", "Note id is required")
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to create note",
			Error:   "Note id is required",
		})
	}

	err := c.Svc.DeleteNote(noteID)
	if err != nil {
		ctx.Logger().Error("Error:", err)
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to delete note",
			Error:   err.Error(),
		})
	}

	return ctx.JSON(http.StatusOK, dtos.Response{
		Data:    nil,
		Message: "Note deleted successfully",
		Error:   nil,
	})
}

// Folders =======================

func (c *StorageController) ListFolders(ctx echo.Context) error {
	folderID := ctx.Get("folder_id").(string)
	if folderID == "" {
		ctx.Logger().Error("Error:", "Folder id is required")
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to get folders list",
			Error:   "Folder id is required",
		})
	}

	folders, err := c.Svc.ListFolders(folderID)
	if err != nil {
		ctx.Logger().Error("Error:", err)
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to get folders list",
			Error:   err.Error(),
		})
	}

	return ctx.JSON(http.StatusOK, dtos.Response{
		Data:    folders,
		Message: "Folders list fetched successfully",
		Error:   nil,
	})
}

func (c *StorageController) CreateFolder(ctx echo.Context) error {
	var input models.CreateFolder
	if err := ctx.Bind(&input); err != nil || input.Title == "" {
		ctx.Logger().Error("Error:", err)
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to create folder",
			Error:   "Title is required",
		})
	}

	folder, err := c.Svc.CreateFolder(input.Title, input.ParentID)
	if err != nil {
		ctx.Logger().Error("Error:", err)
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to create folder",
			Error:   err.Error(),
		})
	}

	return ctx.JSON(http.StatusOK, dtos.Response{
		Data:    folder,
		Message: "Folder created successfully",
		Error:   nil,
	})
}

func (c *StorageController) UpdateFolder(ctx echo.Context) error {
	folderID := ctx.Get("folder_id").(string)
	if folderID == "" {
		ctx.Logger().Error("Error:", "Folder id is required")
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to update folder",
			Error:   "Folder id not found",
		})
	}

	renameFolder := ctx.QueryParam("folder_name")
	if renameFolder == "" {
		ctx.Logger().Error("Error:", "folder name not found")
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to update folder",
			Error:   "Folder name not found",
		})
	}

	err := c.Svc.UpdateFolder(folderID, renameFolder)
	if err != nil {
		ctx.Logger().Error("Error:", err)
		return ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Data:    nil,
			Message: "Failed to update folder",
			Error:   err.Error(),
		})
	}

	return ctx.JSON(http.StatusOK, dtos.Response{
		Data:    nil,
		Message: "Folder updated successfully",
		Error:   nil,
	})
}

func (c *StorageController) DeleteFolder(ctx echo.Context) error {
	folderID := ctx.Get("folder_id").(string)
	if folderID == "" {
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to delete folder",
			Error:   "Folder id not found",
		})
	}

	deleteFolderId := ctx.QueryParam("folder_id")

	if deleteFolderId == "" {
		ctx.Logger().Error("Error:", "Folder id is required")
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to delete folder",
			Error:   "Folder id is required",
		})
	}

	err := c.Svc.DeleteFolder(folderID, deleteFolderId)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Data:    nil,
			Message: "Failed to delete folder",
			Error:   err.Error(),
		})
	}

	return ctx.JSON(http.StatusOK, dtos.Response{
		Data:    nil,
		Message: "Folder deleted successfully",
		Error:   nil,
	})
}

// Resources =======================
func (c *StorageController) ListResources(ctx echo.Context) error {
	folderID := ctx.Get("folder_id").(string)
	if folderID == "" {
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to list resources",
			Error:   "Folder id is required",
		})
	}

	resources, err := c.Svc.ListResources(folderID)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Data:    nil,
			Message: "Failed to list resources",
			Error:   err.Error(),
		})
	}

	return ctx.JSON(http.StatusOK, dtos.Response{
		Data:    resources,
		Message: "Resources fetched successfully",
		Error:   nil,
	})
}

func (c *StorageController) UploadFile(ctx echo.Context) error {
	folderID := ctx.Get("folder_id").(string)

	form, err := ctx.MultipartForm()
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Files uploaded successfully",
			Error:   "Failed to parse multipart form",
		})
	}

	files := form.File["attachments"]

	err = c.Svc.UploadResource(files, folderID)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to upload files",
			Error:   err.Error(),
		})
	}
	return ctx.JSON(http.StatusOK, dtos.Response{
		Data:    nil,
		Message: "Files uploaded successfully",
		Error:   nil,
	})
}

func (c *StorageController) RetrieveResource(ctx echo.Context) error {
	folderID := ctx.Get("folder_id").(string)
	if folderID == "" {
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to list resources",
			Error:   "Folder id is required",
		})
	}

	resourceID := ctx.QueryParam("resource_id")
	if folderID == "" {
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to list resources",
			Error:   "Resource id is required",
		})
	}

	data, mimeType, filename, err := c.Svc.RetrieveResource(resourceID)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, dtos.Response{
			Data:    nil,
			Message: "Failed to retrieve file",
			Error:   err.Error(),
		})
	}
	// Set headers for file download
	ctx.Response().Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	ctx.Response().Header().Set("Content-Type", mimeType)

	// Return the binary content
	return ctx.Blob(http.StatusOK, mimeType, data)
}
