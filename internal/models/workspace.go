package models

// Production is the top-level organization unit returned by the workspace API.
type Production struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	CreatedDate   string   `json:"created_date,omitempty"`
	NumRecordings int      `json:"num_recordings,omitempty"`
	Studios       []Studio `json:"studios,omitempty"`
}

// Studio groups projects within a production.
type Studio struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	CreatedDate   string    `json:"created_date,omitempty"`
	NumRecordings int       `json:"num_recordings,omitempty"`
	Projects      []Project `json:"projects,omitempty"`
}

// Project groups related recordings and exports within a studio.
type Project struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	CreatedDate   string `json:"created_date,omitempty"`
	NumRecordings int    `json:"num_recordings,omitempty"`
}
