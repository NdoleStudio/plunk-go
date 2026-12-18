package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NdoleStudio/plunk-go/internal/helpers"
	"github.com/NdoleStudio/plunk-go/internal/stubs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContactService_Unsubscribe(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer test-key", r.Header.Get("Authorization"))
		switch r.Method + " " + r.URL.EscapedPath() {
		case "GET /contacts":
			assert.Equal(t, "user+test@example.com", r.URL.Query().Get("search"))
			switch r.URL.Query().Get("cursor") {
			case "":
				_, _ = io.WriteString(w, `{"data":[{"id":"other","email":"auser+test@example.com","subscribed":true}],"hasMore":true,"cursor":"page2"}`)
			case "page2":
				_, _ = io.WriteString(w, `{"data":[],"hasMore":true,"nextCursor":"page3"}`)
			case "page3":
				_, _ = io.WriteString(w, `{"data":[{"id":"exact","email":"User+test@example.com","subscribed":false,"snoozedUntil":"2030-01-01T00:00:00Z"}],"hasMore":false}`)
			default:
				http.Error(w, "unexpected cursor", http.StatusBadRequest)
			}
		case "PATCH /contacts/exact":
			body, err := io.ReadAll(r.Body)
			assert.NoError(t, err)
			assert.JSONEq(t, `{"subscribed":false}`, string(body))
			_, _ = io.WriteString(w, `{"id":"exact","email":"User+test@example.com","subscribed":false,"snoozedUntil":null}`)
		default:
			http.Error(w, "unexpected request", http.StatusBadRequest)
		}
	}))
	defer server.Close()

	contact, _, err := New(WithBaseURL(server.URL), WithSecretKey("test-key")).Contacts.Unsubscribe(context.Background(), " user+test@example.com ")
	require.NoError(t, err)
	require.NotNil(t, contact)
	assert.Equal(t, "exact", contact.ID)
	assert.False(t, contact.Subscribed)
	assert.Nil(t, contact.SnoozedUntil)
}

func TestContactService_UnsubscribeNoChange(t *testing.T) {
	for _, tc := range []struct {
		name, page string
		found      bool
	}{
		{"no exact match", `{"data":[{"id":"other","email":"auser@example.com","subscribed":true}],"hasMore":false}`, false},
		{"already unsubscribed", `{"data":[{"id":"exact","email":"user@example.com","subscribed":false}],"hasMore":false}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				_, _ = io.WriteString(w, tc.page)
			}))
			defer server.Close()
			contact, _, err := New(WithBaseURL(server.URL)).Contacts.Unsubscribe(context.Background(), "user@example.com")
			require.NoError(t, err)
			assert.Equal(t, tc.found, contact != nil)
		})
	}
}

func TestContactService_UnsubscribeFailure(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"API failure", http.StatusForbidden, `{"success":false}`},
		{"still subscribed", http.StatusOK, `{"id":"exact","email":"user@example.com","subscribed":true}`},
		{"still snoozed", http.StatusOK, `{"id":"exact","email":"user@example.com","subscribed":false,"snoozedUntil":"2030-01-01T00:00:00Z"}`},
		{"missing state", http.StatusOK, `{"id":"exact","email":"user@example.com"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet {
					_, _ = io.WriteString(w, `{"data":[{"id":"exact","email":"user@example.com","subscribed":true}],"hasMore":false}`)
					return
				}
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer server.Close()
			_, response, err := New(WithBaseURL(server.URL)).Contacts.Unsubscribe(context.Background(), "user@example.com")
			require.Error(t, err)
			require.NotNil(t, response)
			assert.Equal(t, tc.status, response.HTTPResponse.StatusCode)
		})
	}
}

func TestContactService_FindByEmailRejectsRepeatedCursor(t *testing.T) {
	server := helpers.MakeTestServer(http.StatusOK, []byte(`{"data":[],"hasMore":true,"nextCursor":"repeat"}`))
	defer server.Close()
	_, _, err := New(WithBaseURL(server.URL)).Contacts.FindByEmail(context.Background(), "user@example.com")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cursor")
}

func TestContactService_Create(t *testing.T) {
	// Arrange
	apiKey := "test-api-key"
	server := helpers.MakeTestServer(http.StatusOK, stubs.ContactsCreateResponse())
	client := New(WithBaseURL(server.URL), WithSecretKey(apiKey))

	// Act
	contact, response, err := client.Contacts.Create(context.Background(), &ContactCreateRequest{
		Email:      "user@example.com",
		Subscribed: true,
		Data: map[string]any{
			"firstName": "John",
			"lastName":  "Doe",
			"plan":      "premium",
		},
	})

	// Assert
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, response.HTTPResponse.StatusCode)
	jsonContent, _ := json.Marshal(contact)
	assert.JSONEq(t, string(stubs.ContactsCreateResponse()), string(jsonContent))

	// Teardown
	server.Close()
}

func TestContactService_CreateWithError(t *testing.T) {
	// Arrange
	apiKey := "test-api-key"
	server := helpers.MakeTestServer(http.StatusInternalServerError, nil)
	client := New(WithBaseURL(server.URL), WithSecretKey(apiKey))

	// Act
	_, response, err := client.Contacts.Create(context.Background(), &ContactCreateRequest{
		Email:      "user@example.com",
		Subscribed: true,
		Data: map[string]any{
			"firstName": "John",
			"lastName":  "Doe",
			"plan":      "premium",
		},
	})

	// Assert
	assert.NotNil(t, err)
	assert.Equal(t, http.StatusInternalServerError, response.HTTPResponse.StatusCode)

	// Teardown
	server.Close()
}

func TestContactService_Delete(t *testing.T) {
	// Arrange
	apiKey := "test-api-key"
	server := helpers.MakeTestServer(http.StatusNoContent, nil)
	client := New(WithBaseURL(server.URL), WithSecretKey(apiKey))

	// Act
	response, err := client.Contacts.Delete(context.Background(), "contact-id")

	// Assert
	assert.Nil(t, err)
	assert.Equal(t, http.StatusNoContent, response.HTTPResponse.StatusCode)

	// Teardown
	server.Close()
}

func TestContactService_DeleteWithError(t *testing.T) {
	// Arrange
	apiKey := "test-api-key"
	server := helpers.MakeTestServer(http.StatusInternalServerError, nil)
	client := New(WithBaseURL(server.URL), WithSecretKey(apiKey))

	// Act
	response, err := client.Contacts.Delete(context.Background(), "contact-id")

	// Assert
	assert.NotNil(t, err)
	assert.Equal(t, http.StatusInternalServerError, response.HTTPResponse.StatusCode)

	// Teardown
	server.Close()
}

func TestContactService_List(t *testing.T) {
	// Arrange
	apiKey := "test-api-key"
	request := new(http.Request)
	server := helpers.MakeRequestCapturingTestServer(http.StatusOK, stubs.ContactsListResponse(), request)
	client := New(WithBaseURL(server.URL), WithSecretKey(apiKey))
	params := map[string]string{
		"limit":      "10",
		"cursor":     "abc123",
		"subscribed": "true",
		"search":     "user@email.com",
	}

	// Act
	contact, response, err := client.Contacts.List(context.Background(), params)

	// Assert
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, response.HTTPResponse.StatusCode)
	jsonContent, _ := json.Marshal(contact)
	assert.JSONEq(t, string(stubs.ContactsListResponse()), string(jsonContent))

	for key, value := range params {
		assert.Equal(t, value, request.URL.Query().Get(key))
	}

	// Teardown
	server.Close()
}

func TestContactService_ListWithError(t *testing.T) {
	// Arrange
	apiKey := "test-api-key"
	server := helpers.MakeTestServer(http.StatusInternalServerError, nil)
	client := New(WithBaseURL(server.URL), WithSecretKey(apiKey))

	// Act
	_, response, err := client.Contacts.List(context.Background(), map[string]string{})

	// Assert
	assert.NotNil(t, err)
	assert.Equal(t, http.StatusInternalServerError, response.HTTPResponse.StatusCode)

	// Teardown
	server.Close()
}
