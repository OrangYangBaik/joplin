package adapters

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"joplin-backend/models"
	"joplin-backend/utils"
	"mime/multipart"
	"net/http"
	"net/url"
	"time"
)

type JoplinAdapter struct {
	BaseURL string
	Token   string
	Client  *http.Client
}

func NewJoplinAdapter(baseURL, token string) *JoplinAdapter {
	return &JoplinAdapter{
		BaseURL: baseURL,
		Token:   token,
		Client:  &http.Client{Timeout: 10 * time.Second},
	}
}

// folders
func (a *JoplinAdapter) GetFolders() (models.FolderSkeleton, error) {
	resp, err := a.Client.Get(utils.BuildURL("/folders", a.BaseURL, a.Token))
	if err != nil {
		return models.FolderSkeleton{}, err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return models.FolderSkeleton{}, err
	}

	var folders models.FolderSkeleton
	err = json.Unmarshal(bodyBytes, &folders)
	if err != nil {
		return models.FolderSkeleton{}, err
	}
	return folders, nil
}

func (a *JoplinAdapter) CreateFolder(title string, parentID string) (*models.Folder, error) {
	payload := map[string]interface{}{"title": title}
	if parentID != "" {
		payload["parent_id"] = parentID
	}
	body, _ := json.Marshal(payload)

	resp, err := a.Client.Post(utils.BuildURL("/folders", a.BaseURL, a.Token), "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var folder models.Folder
	return &folder, json.NewDecoder(resp.Body).Decode(&folder)
}

func (a *JoplinAdapter) UpdateFolder(id string, title string) error {
	url := utils.BuildURL("/folders/"+id, a.BaseURL, a.Token)
	payload := map[string]string{"title": title}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest(http.MethodPut, url, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := a.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func (a *JoplinAdapter) DeleteFolder(id string) error {
	req, _ := http.NewRequest(http.MethodDelete, utils.BuildURL("/folders/"+id, a.BaseURL, a.Token), nil)
	resp, err := a.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

// notes
func (a *JoplinAdapter) GetNotes(folderId string) (models.NoteSkeleton, error) {
	endpoint := fmt.Sprintf("/folders/%s/notes", folderId)
	resp, err := a.Client.Get(utils.BuildURL(endpoint, a.BaseURL, a.Token))
	if err != nil {
		return models.NoteSkeleton{}, err
	}
	defer resp.Body.Close()
	bodyBytes, err := io.ReadAll(resp.Body)

	if err != nil {
		return models.NoteSkeleton{}, err
	}
	defer resp.Body.Close()

	var notes models.NoteSkeleton
	err = json.Unmarshal(bodyBytes, &notes)
	if err != nil {
		return models.NoteSkeleton{}, err
	}
	return notes, nil
}

func (a *JoplinAdapter) GetNoteDetail(noteDetail models.Note) (models.SingleNote, error) {
	endpoint := fmt.Sprintf("/notes/%s", noteDetail.ID)
	url := utils.BuildURL(endpoint, a.BaseURL, a.Token)
	url += "&fields=id,title,body,updated_time,created_time"

	resp, err := a.Client.Get(url)
	if err != nil {
		return models.SingleNote{}, err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return models.SingleNote{}, err
	}

	var note models.SingleNote
	err = json.Unmarshal(bodyBytes, &note)
	if err != nil {
		return models.SingleNote{}, err
	}

	return note, nil
}

func (a *JoplinAdapter) CreateNote(note models.SingleNote) (*models.SingleNote, error) {
	body, _ := json.Marshal(note)
	resp, err := a.Client.Post(utils.BuildURL("/notes", a.BaseURL, a.Token), "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var created models.SingleNote
	return &created, json.NewDecoder(resp.Body).Decode(&created)
}

func (a *JoplinAdapter) GetNote(noteID string) (*models.SingleNote, error) {
	baseURL := utils.BuildURL(fmt.Sprintf("/notes/%s", noteID), a.BaseURL, a.Token)

	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse URL: %w", err)
	}

	q := u.Query()
	q.Set("fields", "id,title,body,parent_id,created_time,updated_time")
	u.RawQuery = q.Encode()

	resp, err := a.Client.Get(u.String())
	if err != nil {
		return nil, fmt.Errorf("failed to fetch note: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var note models.SingleNote
	if err := json.NewDecoder(resp.Body).Decode(&note); err != nil {
		return nil, fmt.Errorf("failed to decode note response: %w", err)
	}

	return &note, nil
}

func (a *JoplinAdapter) UpdateNote(id string, note models.SingleNote) error {
	url := utils.BuildURL("/notes/"+id, a.BaseURL, a.Token)
	body, _ := json.Marshal(note)

	req, _ := http.NewRequest(http.MethodPut, url, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := a.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func (a *JoplinAdapter) DeleteNote(id string) error {
	req, _ := http.NewRequest(http.MethodDelete, utils.BuildURL("/notes/"+id, a.BaseURL, a.Token), nil)

	resp, err := a.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

// files
func (a *JoplinAdapter) UploadResource(fileHeader *multipart.FileHeader, folderID string) (string, error) {
	src, err := fileHeader.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("data", fileHeader.Filename)
	if err != nil {
		return "", err
	}
	if _, err = io.Copy(part, src); err != nil {
		return "", err
	}

	props := map[string]interface{}{
		"title": fileHeader.Filename,
	}
	if folderID != "" {
		props["parent_id"] = folderID
	}

	propsJSON, err := json.Marshal(props)
	if err != nil {
		return "", err
	}

	if err := writer.WriteField("props", string(propsJSON)); err != nil {
		return "", err
	}

	if err := writer.Close(); err != nil {
		return "", err
	}

	url := utils.BuildURL("/resources", a.BaseURL, a.Token)

	req, err := http.NewRequest("POST", url, body)
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := a.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		errBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("upload failed: %s, body: %s", resp.Status, string(errBody))
	}

	var res struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to decode JSON response: %v, body: %s", err, string(bodyBytes))
	}

	return res.ID, nil
}

func (a *JoplinAdapter) RetrieveResource(resourceID string) ([]byte, string, string, error) {
	metaURL := fmt.Sprintf("%s/resources/%s?fields=id,title,mime,filename,size,created_time,updated_time&token=%s", a.BaseURL, resourceID, a.Token)
	metaResp, err := a.Client.Get(metaURL)
	if err != nil {
		return nil, "", "", err
	}
	defer metaResp.Body.Close()

	if metaResp.StatusCode != http.StatusOK {
		return nil, "", "", fmt.Errorf("failed to get resource metadata: %s", metaResp.Status)
	}

	var metadata struct {
		Filename string `json:"title"`
		Mime     string `json:"mime"`
	}
	if err := json.NewDecoder(metaResp.Body).Decode(&metadata); err != nil {
		return nil, "", "", err
	}

	fileURL := utils.BuildURL("/resources/"+resourceID+"/file", a.BaseURL, a.Token)
	resp, err := a.Client.Get(fileURL)
	if err != nil {
		return nil, "", "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, "", "", fmt.Errorf("failed to retrieve resource file, status: %s", resp.Status)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", "", err
	}

	return data, metadata.Mime, metadata.Filename, nil
}

func (a *JoplinAdapter) GetNotesInFolder(folderID string) ([]models.Note, error) {
	url := fmt.Sprintf("%s/folders/%s/notes?fields=id,body&token=%s", a.BaseURL, folderID, a.Token)
	resp, err := a.Client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get notes in folder: %s", string(body))
	}

	var result struct {
		Items []models.Note `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result.Items, nil
}

func (a *JoplinAdapter) GetNoteResources(noteID string) ([]models.Resource, error) {
	endpoint := fmt.Sprintf("/notes/%s/resources", noteID)
	resp, err := a.Client.Get(utils.BuildURL(endpoint, a.BaseURL, a.Token))
	if err != nil {
		return nil, fmt.Errorf("failed to fetch note resources: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var resourcesResponse struct {
		Items []models.Resource `json:"items"`
	}

	err = json.Unmarshal(bodyBytes, &resourcesResponse)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal resources response: %w", err)
	}

	return resourcesResponse.Items, nil
}

func (a *JoplinAdapter) GetAllResources() ([]models.Resource, error) {
	url := fmt.Sprintf("%s/resources?fields=id,title,mime&token=%s", a.BaseURL, a.Token)
	resp, err := a.Client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get resources: %s", string(body))
	}

	var result struct {
		Items []models.Resource `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result.Items, nil
}

func (a *JoplinAdapter) GetResourceByID(resourceID string) (models.Resource, error) {
	url := fmt.Sprintf("%s/resources/%s?fields=id,title,mime&token=%s", a.BaseURL, resourceID, a.Token)
	resp, err := a.Client.Get(url)
	if err != nil {
		return models.Resource{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return models.Resource{}, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	var resource models.Resource
	if err := json.NewDecoder(resp.Body).Decode(&resource); err != nil {
		return models.Resource{}, err
	}
	return resource, nil
}
