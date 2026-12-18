package client

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// contactService is the API client for the `/contacts` endpoint
type contactService service

// Create creates or updates a contact by email.
//
// API Docs: https://next-wiki.useplunk.com/api-reference/contacts/createContact
func (service *contactService) Create(ctx context.Context, params *ContactCreateRequest) (*ContactCreateResponse, *Response, error) {
	request, err := service.client.newRequestWithSecretKey(ctx, http.MethodPost, "/contacts", params)
	if err != nil {
		return nil, nil, err
	}

	return doJSON[ContactCreateResponse](service.client, request)
}

// Update patches an existing contact by ID without creating a new contact.
//
// API Docs: https://docs.useplunk.com/api-reference/contacts/updateContact
func (service *contactService) Update(ctx context.Context, contactID string, params *ContactUpdateRequest) (*Contact, *Response, error) {
	if strings.TrimSpace(contactID) == "" || params == nil {
		return nil, nil, errors.New("contact ID and update parameters are required")
	}
	request, err := service.client.newRequestWithSecretKey(ctx, http.MethodPatch, "/contacts/"+url.PathEscape(contactID), params)
	if err != nil {
		return nil, nil, err
	}
	return doJSON[Contact](service.client, request)
}

// Delete a contact permanently by ID
//
// API Docs: https://next-wiki.useplunk.com/api-reference/contacts/deleteContact
func (service *contactService) Delete(ctx context.Context, contactID string) (*Response, error) {
	request, err := service.client.newRequestWithSecretKey(ctx, http.MethodDelete, "/contacts/"+url.PathEscape(contactID), nil)
	if err != nil {
		return nil, err
	}

	return service.client.do(request)
}

// List a paginated list of contacts with cursor-based pagination
//
// API Docs: https://next-wiki.useplunk.com/api-reference/contacts/listContacts
func (service *contactService) List(ctx context.Context, params map[string]string) (*ContactListResponse, *Response, error) {
	request, err := service.client.newRequestWithSecretKey(ctx, http.MethodGet, "/contacts", nil)
	if err != nil {
		return nil, nil, err
	}

	return doJSON[ContactListResponse](service.client, service.client.addURLParams(request, params))
}
