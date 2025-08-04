package models

type FolderSkeleton struct {
	Items []Folder `json:"items"`
}

type Folder struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	ParentID string `json:"parent_id,omitempty"`
}

type FolderTree struct {
	ID       string       `json:"id"`
	Title    string       `json:"title"`
	ParentID string       `json:"parent_id"`
	Children []FolderTree `json:"children,omitempty"`
}

type CreateFolder struct {
	Title    string `json:"title"`
	ParentID string `json:"parent_id,omitempty"`
}

type NoteSkeleton struct {
	Items []Note `json:"items"`
}

type SingleNote struct {
	ID        string `json:"id,omitempty"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	ParentID  string `json:"parent_id,omitempty"`
	CreatedAt int64  `json:"created_time,omitempty"`
	UpdatedAt int64  `json:"updated_time,omitempty"`
}

type Note struct {
	ID       string `json:"id"`
	Title    string `json:"title,omitempty"`
	Body     string `json:"body,omitempty"`
	ParentID string `json:"parent_id,omitempty"`
}

type NoteWithResources struct {
	Note      SingleNote `json:"note"`
	Resources []Resource `json:"resources"`
}

type CreateNoteInput struct {
	Title    string
	Body     string
	ParentID string
}

type Resource struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Mime  string `json:"mime"`
}
