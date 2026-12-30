package microservices

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type edgeletAPIHttpClient struct {
	options       ClientOptions
	hosts         *hostSelector
	tokenProvider func(string) (string, error)
}

func newEdgeletAPIHttpClient(options ClientOptions, hosts *hostSelector) *edgeletAPIHttpClient {
	return &edgeletAPIHttpClient{options: options, hosts: hosts, tokenProvider: readBearerToken}
}

func (client *edgeletAPIHttpClient) getConfig() (map[string]any, error) {
	resp, err := client.makeRequest(http.MethodGet, URLGetConfigV1, nil)
	if err != nil {
		return nil, err
	}
	payload, ok := resp["config"]
	if !ok {
		return nil, errors.New("missing config payload in response")
	}
	switch typed := payload.(type) {
	case map[string]any:
		return typed, nil
	case string:
		config := make(map[string]any)
		if err := json.Unmarshal([]byte(typed), &config); err != nil {
			return nil, fmt.Errorf("failed to decode config string payload: %w", err)
		}
		return config, nil
	default:
		return nil, fmt.Errorf("unsupported config payload type: %T", payload)
	}
}

func (client *edgeletAPIHttpClient) getConfigIntoStruct(config any) error {
	configMap, err := client.getConfig()
	if err != nil {
		return err
	}
	configBytes, err := json.Marshal(configMap)
	if err != nil {
		return fmt.Errorf("failed to marshal config payload: %w", err)
	}
	if err := json.Unmarshal(configBytes, config); err != nil {
		return fmt.Errorf("failed to decode config into target struct: %w", err)
	}
	return nil
}

func (client *edgeletAPIHttpClient) makeRequest(method, path string, body io.Reader) (map[string]any, error) {
	httpClient, err := buildHTTPClient(client.options)
	if err != nil {
		return nil, fmt.Errorf("failed to build HTTP client: %w", err)
	}

	if _, err := client.tokenProvider(client.options.TokenPath); err != nil {
		return nil, fmt.Errorf("failed to load bearer token: %w", err)
	}

	var result map[string]any
	err = client.hosts.try(path, func(host string) (bool, error) {
		// Read the token for each attempt: Edgelet replaces it from time to time.
		token, err := client.tokenProvider(client.options.TokenPath)
		if err != nil {
			return false, fmt.Errorf("failed to load bearer token: %w", err)
		}
		req, err := http.NewRequest(method, client.options.restBaseURLForHost(host)+path, body)
		if err != nil {
			return false, err
		}
		req.Header.Set("Accept", ApplicationJSON)
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := httpClient.Do(req)
		if err != nil {
			return false, err
		}
		responseBody, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			return false, err
		}
		result, err = parseEdgeletAPIEnvelope(responseBody, resp.StatusCode)
		// Another service can listen on the port of a fallback host. Its errors have no code.
		var apiErr *EdgeletAPIError
		return err == nil || (errors.As(err, &apiErr) && apiErr.Code != ""), err
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
