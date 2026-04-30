package models

// CreateRegistrantRequest registers an audience member for a webinar event.
// CustomFields is interface{} because Riverside's docs describe it as a map
// while the sample request uses an array of label/value objects.
type CreateRegistrantRequest struct {
	Email        string      `json:"email"`
	FirstName    string      `json:"first_name"`
	LastName     string      `json:"last_name"`
	CustomFields interface{} `json:"custom_fields,omitempty"`
}

// CreateRegistrantResponse is returned after successful registration.
type CreateRegistrantResponse struct {
	EventID string `json:"event_id"`
	JoinURL string `json:"join_url"`
}

// ListRegistrantsParams holds query parameters for listing event registrants.
type ListRegistrantsParams struct {
	Limit        int
	Cursor       string
	Sort         string
	Order        string
	Approved     *bool
	Participated *bool
	Search       string
	UpdatedAfter string
}

// RegistrantListResponse is Riverside's cursor-paginated registrant list.
type RegistrantListResponse struct {
	EventID string         `json:"event_id"`
	Items   []Registrant   `json:"items"`
	Page    RegistrantPage `json:"page"`
}

// RegistrantListAllResponse is used when auto-paginating all registrants.
type RegistrantListAllResponse struct {
	EventID string       `json:"event_id"`
	Items   []Registrant `json:"items"`
}

// RegistrantPage carries cursor pagination metadata.
type RegistrantPage struct {
	Limit      int    `json:"limit"`
	NextCursor string `json:"next_cursor,omitempty"`
	TotalItems int    `json:"total_items,omitempty"`
}

// Registrant describes an event registrant.
type Registrant struct {
	FirstName      string                 `json:"first_name"`
	LastName       string                 `json:"last_name,omitempty"`
	Email          string                 `json:"email"`
	RegisteredAt   string                 `json:"registered_at,omitempty"`
	Approved       bool                   `json:"approved"`
	JoinURL        string                 `json:"join_url,omitempty"`
	Participated   bool                   `json:"participated"`
	AttendanceRate *float64               `json:"attendance_rate,omitempty"`
	Duration       string                 `json:"duration,omitempty"`
	Referrer       string                 `json:"referrer,omitempty"`
	UTM            map[string]interface{} `json:"utm,omitempty"`
	CustomFields   map[string]interface{} `json:"custom_fields,omitempty"`
}
