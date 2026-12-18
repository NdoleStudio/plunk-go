package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/NdoleStudio/plunk-go/internal/helpers"
	"github.com/NdoleStudio/plunk-go/internal/stubs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContactService_Update(t *testing.T) {
	subscribed := false
	for _, tc := range []struct {
		name     string
		params   ContactUpdateRequest
		wantBody string
	}{
		{"explicit opt-out", ContactUpdateRequest{Subscribed: &subscribed}, `{"subscribed":false}`},
		{"preserve subscription", ContactUpdateRequest{Email: "new@example.com"}, `{"email":"new@example.com"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := new(http.Request)
			server := helpers.MakeRequestCapturingTestServer(http.StatusOK, []byte(`{"id":"a/b","email":"new@example.com","subscribed":false}`), request)
			defer server.Close()
			client := New(WithBaseURL(server.URL), WithSecretKey("test-key"))

			contact, _, err := client.Contacts.Update(t.Context(), "a/b", &tc.params)
			require.NoError(t, err)
			assert.Equal(t, "a/b", contact.ID)
			assert.False(t, contact.Subscribed)
			assert.Equal(t, "Bearer test-key", request.Header.Get("Authorization"))
			assert.Equal(t, http.MethodPatch, request.Method)
			assert.Equal(t, "/contacts/a%2Fb", request.URL.EscapedPath())
			body, err := io.ReadAll(request.Body)
			require.NoError(t, err)
			assert.JSONEq(t, tc.wantBody, string(body))
		})
	}
}

func TestContactService_UpdateFailure(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"API failure", http.StatusForbidden, `{"success":false}`},
		{"malformed response", http.StatusOK, `{`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := helpers.MakeTestServer(tc.status, []byte(tc.body))
			defer server.Close()
			client := New(WithBaseURL(server.URL))
			_, response, err := client.Contacts.Update(t.Context(), "id", &ContactUpdateRequest{Email: "user@example.com"})
			require.Error(t, err)
			require.NotNil(t, response)
			assert.Equal(t, tc.status, response.HTTPResponse.StatusCode)
		})
	}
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
