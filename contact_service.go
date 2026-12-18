package client

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// contactService is the API client for the `/contacts` endpoint
type contactService service

// FindByEmail returns the exact, case-insensitive match or a nil contact if absent.
func (service *contactService) FindByEmail(ctx context.Context, email string) (*Contact, *Response, error) {
	email = strings.TrimSpace(email)
	if email == "" {
		return nil, nil, errors.New("contact email is required")
	}
	params := map[string]string{"search": email, "limit": "100"}
	seen := make(map[string]bool)
	for {
		page, response, err := service.List(ctx, params)
		if err != nil {
			return nil, response, err
		}
		if page.Data == nil {
			return nil, response, errors.New("invalid contacts page")
		}
		for i := range page.Data {
			contact := &page.Data[i]
			if strings.EqualFold(strings.TrimSpace(contact.Email), email) {
				if contact.ID == "" {
					return nil, response, errors.New("missing contact ID")
				}
				return contact, response, nil
			}
		}
		if !page.HasMore {
			return nil, response, nil
		}
		cursor := page.Cursor
		if cursor == "" && page.NextCursor != nil {
			cursor = *page.NextCursor
		}
		if cursor == "" || seen[cursor] {
			return nil, response, errors.New("missing or repeated contacts cursor")
		}
		seen[cursor] = true
		params["cursor"] = cursor
	}
}

// Unsubscribe disables marketing emails without creating a missing contact.
// It returns a nil contact if the email was not found.
func (service *contactService) Unsubscribe(ctx context.Context, email string) (*Contact, *Response, error) {
	contact, response, err := service.FindByEmail(ctx, email)
	if err != nil || contact == nil || (!contact.Subscribed && contact.SnoozedUntil == nil) {
		return contact, response, err
	}

	request, err := service.client.newRequestWithSecretKey(ctx, http.MethodPatch, "/contacts/"+url.PathEscape(contact.ID), map[string]bool{"subscribed": false})
	if err != nil {
		return nil, nil, err
	}
	response, err = service.client.do(request)
	if err != nil {
		return nil, response, err
	}
	var result struct {
		Contact
		Subscribed *bool `json:"subscribed"`
	}
	if err = json.Unmarshal(*response.Body, &result); err != nil {
		return nil, response, err
	}
	if result.ID != contact.ID || result.Subscribed == nil || *result.Subscribed || result.SnoozedUntil != nil {
		return nil, response, errors.New("unsubscribe not confirmed by Plunk")
	}
	return &result.Contact, response, nil
}

// Create a new contact or update existing (upsert by email)
//
// API Docs: https://next-wiki.useplunk.com/api-reference/contacts/createContact
func (service *contactService) Create(ctx context.Context, params *ContactCreateRequest) (*ContactCreateResponse, *Response, error) {
	request, err := service.client.newRequestWithSecretKey(ctx, http.MethodPost, "/contacts", params)
	if err != nil {
		return nil, nil, err
	}

	response, err := service.client.do(request)
	if err != nil {
		return nil, response, err
	}

	contact := new(ContactCreateResponse)
	if err = json.Unmarshal(*response.Body, contact); err != nil {
		return nil, response, err
	}

	return contact, response, nil
}

// Delete a contact permanently by ID
//
// API Docs: https://next-wiki.useplunk.com/api-reference/contacts/deleteContact
func (service *contactService) Delete(ctx context.Context, contactID string) (*Response, error) {
	request, err := service.client.newRequestWithSecretKey(ctx, http.MethodDelete, "/contacts/"+contactID, nil)
	if err != nil {
		return nil, err
	}

	response, err := service.client.do(request)
	if err != nil {
		return response, err
	}

	return response, nil
}

// List a paginated list of contacts with cursor-based pagination
//
// API Docs: https://next-wiki.useplunk.com/api-reference/contacts/listContacts
func (service *contactService) List(ctx context.Context, params map[string]string) (*ContactListResponse, *Response, error) {
	request, err := service.client.newRequestWithSecretKey(ctx, http.MethodGet, "/contacts", nil)
	if err != nil {
		return nil, nil, err
	}

	response, err := service.client.do(service.client.addURLParams(request, params))
	if err != nil {
		return nil, response, err
	}

	contacts := new(ContactListResponse)
	if err = json.Unmarshal(*response.Body, contacts); err != nil {
		return nil, response, err
	}

	return contacts, response, nil
}
