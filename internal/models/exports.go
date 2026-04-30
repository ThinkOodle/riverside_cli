package models

// ListExportsParams holds query parameters for listing exports.
type ListExportsParams struct {
	StudioID  string
	ProjectID string
	StartDate string
	EndDate   string
	Page      *int
}

// ExportListResponse is Riverside's paginated export list response.
type ExportListResponse struct {
	Page        int      `json:"page"`
	NextPageURL *string  `json:"next_page_url"`
	TotalItems  int      `json:"total_items"`
	TotalPages  int      `json:"total_pages"`
	Data        []Export `json:"data"`
}

// Export describes an exported Riverside edit.
type Export struct {
	ID          string      `json:"id,omitempty"`
	ExportID    string      `json:"export_id,omitempty"`
	Name        string      `json:"name,omitempty"`
	ProjectID   string      `json:"project_id,omitempty"`
	ProjectName string      `json:"project_name,omitempty"`
	StudioID    string      `json:"studio_id,omitempty"`
	StudioName  string      `json:"studio_name,omitempty"`
	Status      string      `json:"status,omitempty"`
	CreatedDate string      `json:"created_date,omitempty"`
	Size        *int64      `json:"size,omitempty"`
	Type        string      `json:"type,omitempty"`
	Quality     string      `json:"quality,omitempty"`
	DownloadURL string      `json:"download_url,omitempty"`
	Error       interface{} `json:"error,omitempty"`
}
