package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"joplin-backend/adapters"
	"joplin-backend/models"
	"joplin-backend/repositories"
	"joplin-backend/utils"
	"mime/multipart"
	"sync"
)

type StorageService struct {
	repository repositories.UserRepository
	adapter    *adapters.JoplinAdapter
}

func NewStorageService(repo repositories.UserRepository, adapter *adapters.JoplinAdapter) *StorageService {
	return &StorageService{
		repository: repo,
		adapter:    adapter,
	}
}

// notes
func (s *StorageService) GetNoteDetailWithResources(folderID string, noteReq models.Note) (*models.NoteWithResources, error) {
	note, err := s.GetNoteDetail(folderID, noteReq)
	if err != nil {
		return nil, fmt.Errorf("failed to get note details: %w", err)
	}

	resources, err := s.GetNoteResources(note.ID)
	if err != nil {
		return &models.NoteWithResources{
			Note:      note,
			Resources: []models.Resource{},
		}, nil
	}

	return &models.NoteWithResources{
		Note:      note,
		Resources: resources,
	}, nil
}

func (s *StorageService) GetNoteResources(noteID string) ([]models.Resource, error) {
	resources, err := s.adapter.GetNoteResources(noteID)
	if err != nil {
		return []models.Resource{}, err
	}

	detailedResources := make([]models.Resource, len(resources))

	for i, resource := range resources {
		detail, _ := s.adapter.GetResourceByID(resource.ID)

		resource.Mime = detail.Mime
		resource.Title = detail.Title

		detailedResources[i] = resource
	}

	return detailedResources, nil
}

func (s *StorageService) GetNoteDetail(folderId string, req models.Note) (models.SingleNote, error) {
	if req.ParentID == "" {
		req.ParentID = folderId
	}

	note, err := s.adapter.GetNoteDetail(req)
	if err != nil {
		return models.SingleNote{}, err
	}

	return note, nil
}

func (s *StorageService) ListNotes(folderID string) ([]models.Note, error) {
	var allNotes []models.Note

	var collectNotes func(string) error
	collectNotes = func(currentFolderID string) error {
		notes, err := s.adapter.GetNotes(currentFolderID)
		if err != nil {
			return err
		}

		for _, n := range notes.Items {
			allNotes = append(allNotes, models.Note{
				ID:       n.ID,
				ParentID: n.ParentID,
				Title:    n.Title,
			})
		}

		childFolders, err := s.ListFolders(currentFolderID)
		if err != nil {
			return err
		}

		for _, child := range childFolders {
			if err := collectNotes(child.ID); err != nil {
				return err
			}
		}

		return nil
	}

	if err := collectNotes(folderID); err != nil {
		return nil, err
	}

	return allNotes, nil
}

func (s *StorageService) CreateNote(folderID string, input models.CreateNoteInput, files []*multipart.FileHeader, folderTree string) error {
	if input.ParentID == "" {
		input.ParentID = folderID
	}

	var folderList []map[string]interface{}
	if err := json.Unmarshal([]byte(folderTree), &folderList); err != nil {
		return fmt.Errorf("invalid folder_tree format: %w", err)
	}

	tree := make(map[string][]string)
	for _, folder := range folderList {
		id, _ := folder["id"].(string)
		parentID, _ := folder["parent_id"].(string)
		tree[parentID] = append(tree[parentID], id)
	}

	descendants := make(map[string]bool)
	var collect func(string)
	collect = func(id string) {
		for _, child := range tree[id] {
			descendants[child] = true
			collect(child)
		}
	}
	collect(folderID)

	if input.ParentID != "" && input.ParentID != folderID && !descendants[input.ParentID] {
		return errors.New("invalid parent_id: not under root folder")
	}

	note := models.SingleNote{
		Title:    input.Title,
		Body:     input.Body,
		ParentID: input.ParentID,
	}

	createdNote, err := s.adapter.CreateNote(note)
	if err != nil {
		return fmt.Errorf("failed to create note: %w", err)
	}

	var attachmentLinks []string
	for _, file := range files {
		resID, err := s.adapter.UploadResource(file, folderID)
		if err != nil {
			return fmt.Errorf("failed to upload resource: %w", err)
		}

		if utils.IsImageFile(file.Filename) {
			link := fmt.Sprintf("![%s](:/%s)", file.Filename, resID)
			attachmentLinks = append(attachmentLinks, link)
		} else {
			link := fmt.Sprintf("[%s](:/%s)", file.Filename, resID)
			attachmentLinks = append(attachmentLinks, link)
		}
	}

	if len(attachmentLinks) > 0 {
		createdNote.Body += "\n\n" + fmt.Sprintf("%s", utils.JoinLines(attachmentLinks))
		if err := s.adapter.UpdateNote(createdNote.ID, *createdNote); err != nil {
			return fmt.Errorf("failed to update note body with attachments: %w", err)
		}
	}

	return nil
}

func (s *StorageService) UpdateNote(folderID string, data models.SingleNote) error {
	if data.ParentID == "" {
		data.ParentID = folderID
	}

	existingNote, err := s.adapter.GetNote(data.ID)
	if err != nil {
		return fmt.Errorf("failed to fetch existing note: %w", err)
	}

	existingNote.Body += "\n" + data.Body

	return s.adapter.UpdateNote(data.ID, *existingNote)
}

func (s *StorageService) DeleteNote(noteID string) error {
	return s.adapter.DeleteNote(noteID)
}

// folders
func (s *StorageService) ListFolders(userFolderId string) ([]models.FolderTree, error) {
	folders, err := s.adapter.GetFolders()
	if err != nil {
		return nil, err
	}

	folderMap := make(map[string]models.FolderTree)
	for _, f := range folders.Items {
		folderMap[f.ID] = models.FolderTree{
			ID:       f.ID,
			Title:    f.Title,
			ParentID: f.ParentID,
		}
	}

	treeMap := make(map[string]*models.FolderTree)
	for id, folder := range folderMap {
		if id == userFolderId || folder.ParentID == userFolderId {
			f := folder
			treeMap[id] = &f
		}
	}

	var roots []models.FolderTree
	for _, folder := range treeMap {
		if folder.ParentID == userFolderId {
			roots = append(roots, *folder)
		} else if parent, ok := treeMap[folder.ParentID]; ok {
			parent.Children = append(parent.Children, *folder)
		}
	}

	return roots, nil
}

func (s *StorageService) CreateFolder(title string, parentID string) (*models.Folder, error) {
	return s.adapter.CreateFolder(title, parentID)
}

func (s *StorageService) UpdateFolder(id string, title string) error {
	if id == "" {
		return fmt.Errorf("folder ID is required")
	}
	if title == "" {
		return fmt.Errorf("new title is required")
	}
	return s.adapter.UpdateFolder(id, title)
}

func (s *StorageService) DeleteFolder(folderId string, deleteFolderId string) error {
	folders, err := s.ListFolders(folderId)
	if err != nil {
		return err
	}

	var folderExists func(targetID string, folders []models.FolderTree) bool
	folderExists = func(targetID string, folders []models.FolderTree) bool {
		for _, folder := range folders {
			if folder.ID == targetID {
				return true
			}
			if folderExists(targetID, folder.Children) {
				return true
			}
		}
		return false
	}

	if !folderExists(folderId, folders) {
		return fmt.Errorf("unauthorized or folder not found: %s", folderId)
	}

	if err := s.adapter.DeleteFolder(folderId); err != nil {
		return fmt.Errorf("failed to delete folder %s: %w", folderId, err)
	}

	return nil
}

// resources
func (s *StorageService) ListResources(folderID string) ([]models.Resource, error) {
	notes, err := s.adapter.GetNotesInFolder(folderID)
	if err != nil {
		return nil, fmt.Errorf("get notes failed: %w", err)
	}

	resourceIDs := utils.ExtractResourceIDsFromNotes(notes)
	if len(resourceIDs) == 0 {
		return []models.Resource{}, nil
	}

	resources := make([]models.Resource, 0, len(resourceIDs))
	var wg sync.WaitGroup
	var mu sync.Mutex
	var fetchErr error

	const maxConcurrent = 5
	sem := make(chan struct{}, maxConcurrent)

	for id := range resourceIDs {
		wg.Add(1)
		go func(resID string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			resource, err := s.adapter.GetResourceByID(resID)
			if err != nil {
				mu.Lock()
				if fetchErr == nil {
					fetchErr = fmt.Errorf("failed to fetch resource %s: %w", resID, err)
				}
				mu.Unlock()
				return
			}

			mu.Lock()
			resources = append(resources, resource)
			mu.Unlock()
		}(id)
	}

	wg.Wait()

	if fetchErr != nil {
		return nil, fetchErr
	}
	return resources, nil
}

func (s *StorageService) UploadResource(files []*multipart.FileHeader, folderID string) error {
	for _, file := range files {
		_, err := s.adapter.UploadResource(file, folderID)
		if err != nil {
			return fmt.Errorf("failed to upload resource: %w", err)
		}
	}
	return nil
}

func (s *StorageService) RetrieveResource(resourceID string) ([]byte, string, string, error) {
	return s.adapter.RetrieveResource(resourceID)
}
