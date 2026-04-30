package models

// DownloadResult reports a successful file write for download commands.
type DownloadResult struct {
	Path         string `json:"path"`
	BytesWritten int    `json:"bytes_written"`
}

// DeleteResult reports a successful delete operation.
type DeleteResult struct {
	ID      string `json:"id"`
	Deleted bool   `json:"deleted"`
	Status  string `json:"status,omitempty"`
}
