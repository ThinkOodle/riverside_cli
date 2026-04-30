package models

// ListRecordingsParams holds query parameters for listing recordings.
type ListRecordingsParams struct {
	StudioID  string
	ProjectID string
	StartDate string
	EndDate   string
	Page      *int
}

// RecordingListResponse is Riverside's paginated recording list response.
type RecordingListResponse struct {
	Page        int         `json:"page"`
	NextPageURL *string     `json:"next_page_url"`
	TotalItems  int         `json:"total_items"`
	TotalPages  int         `json:"total_pages"`
	Data        []Recording `json:"data"`
}

// Recording describes a Riverside recording with tracks, media files, and
// optional transcription files.
type Recording struct {
	ID            string         `json:"id,omitempty"`
	RecordingID   string         `json:"recording_id,omitempty"`
	Name          string         `json:"name,omitempty"`
	ProjectID     string         `json:"project_id,omitempty"`
	ProjectName   string         `json:"project_name,omitempty"`
	StudioID      string         `json:"studio_id,omitempty"`
	StudioName    string         `json:"studio_name,omitempty"`
	Status        string         `json:"status,omitempty"`
	CreatedDate   string         `json:"created_date,omitempty"`
	Tracks        []Track        `json:"tracks,omitempty"`
	Transcription *Transcription `json:"transcription,omitempty"`
}

// Track reflects one participant, screenshare, or media-board recording track.
type Track struct {
	ID     string `json:"id"`
	Type   string `json:"type,omitempty"`
	Status string `json:"status,omitempty"`
	Files  []File `json:"files,omitempty"`
}

// File describes a downloadable media file.
type File struct {
	Name        string `json:"name,omitempty"`
	Size        *int64 `json:"size,omitempty"`
	Type        string `json:"type,omitempty"`
	DownloadURL string `json:"download_url,omitempty"`
}

// Transcription describes transcription availability for a recording.
type Transcription struct {
	Status string              `json:"status,omitempty"`
	Files  []TranscriptionFile `json:"files,omitempty"`
}

// TranscriptionFile describes a downloadable transcript variant.
type TranscriptionFile struct {
	Type        string `json:"type,omitempty"`
	DownloadURL string `json:"download_url,omitempty"`
}
