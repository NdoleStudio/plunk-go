package client

import (
	"context"
	"net/http"
)

// trackerService is the API client for the /v1/track endpoint.
type trackerService service

// TrackEvent tracks an event for a contact.
//
// API Docs: https://next-wiki.useplunk.com/api-reference/public-api/trackEvent
func (service *trackerService) TrackEvent(ctx context.Context, params *TrackEventRequest) (*TrackEventResponse, *Response, error) {
	request, err := service.client.newRequestWithPublicKey(ctx, http.MethodPost, "/v1/track", params)
	if err != nil {
		return nil, nil, err
	}

	return doJSON[TrackEventResponse](service.client, request)
}
