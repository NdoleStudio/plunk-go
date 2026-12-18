package client

import "time"

// Contact represents a contact object in the system
type Contact struct {
	ID           string         `json:"id"`
	Email        string         `json:"email"`
	Subscribed   bool           `json:"subscribed"`
	SnoozedUntil *time.Time     `json:"snoozedUntil,omitempty"`
	ProjectID    string         `json:"projectId"`
	Data         map[string]any `json:"data,omitempty"`
	CreatedAt    time.Time      `json:"createdAt"`
	UpdatedAt    time.Time      `json:"updatedAt"`
}

// ContactCreateRequest represents the payload to create or update a contact
type ContactCreateRequest struct {
	Email      string         `json:"email"`
	Subscribed bool           `json:"subscribed"`
	Data       map[string]any `json:"data,omitempty"`
}

// ContactUpdateRequest contains only the fields to change.
// A nil Subscribed leaves the subscription unchanged.
type ContactUpdateRequest struct {
	Email      string         `json:"email,omitempty"`
	Subscribed *bool          `json:"subscribed,omitempty"`
	Data       map[string]any `json:"data,omitempty"`
}

// ContactListRequest represents the payload to list contacts with optional filters
type ContactListRequest struct {
	Limit      *int    `json:"limit"`
	Cursor     *string `json:"cursor"`
	Subscribed *bool   `json:"subscribed"`
	Search     *string `json:"search"`
}

// ContactCreateResponse represents the response from creating or updating a contact
type ContactCreateResponse struct {
	Contact
	Meta struct {
		IsNew    bool `json:"isNew"`
		IsUpdate bool `json:"isUpdate"`
	} `json:"_meta"`
}

// ContactListResponse represents the response from listing contacts
type ContactListResponse struct {
	Data       []Contact `json:"data"`
	Total      int       `json:"total"`
	HasMore    bool      `json:"hasMore"`
	Cursor     string    `json:"cursor,omitempty"`
	NextCursor *string   `json:"nextCursor"`
}
