package models

type Task struct {
	ID        string `json:"uuid"`
	Title     string `json:"title"`
	Done      bool   `json:"done"`
	CreatedAt string `json:"created_at,omitempty"`
}

type TaskCreate struct {
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

type TaskUpdate struct {
	Title string `json:"title"`
	Done  bool   `json:"done"`
}
