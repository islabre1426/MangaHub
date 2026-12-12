package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type API struct {
	Host string
}

type APIError struct {
	Error string `json:"error"`
}

func (api *API) CallAPI(method string, endpoint string, request any, response any, jwtToken string) *APIError {
	var apiError APIError
	client := &http.Client{}

	payload, err := json.Marshal(request)
	if err != nil {
		apiError.Error = fmt.Sprintf("Failed to encode request for %s: %v", endpoint, err)
		return &apiError
	}

	req, err := http.NewRequest(method, api.Host+endpoint, bytes.NewReader(payload))
	if err != nil {
		apiError.Error = fmt.Sprintf("Failed to create request for %s: %v", endpoint, err)
		return &apiError
	}

	if jwtToken != "" {
		req.Header.Add("Token", jwtToken)
	}

	res, err := client.Do(req)
	if err != nil {
		apiError.Error = fmt.Sprintf("Failed to request to %s: %v", endpoint, err)
		return &apiError
	}

	body, err := io.ReadAll(res.Body)
	defer res.Body.Close()

	if res.StatusCode > 399 {
		if err := json.Unmarshal(body, &apiError); err != nil {
			apiError.Error = fmt.Sprintf("Failed to decode error message from %s: %v", endpoint, err)
		}

		return &apiError
	}

	if err := json.Unmarshal(body, response); err != nil {
		apiError.Error = fmt.Sprintf("Failed to decode response from %s: %v", endpoint, err)

		return &apiError
	}

	return nil
}
