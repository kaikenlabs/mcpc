package registry

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// Client handles communication with the MCP registry API
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient creates a new registry client
func NewClient() *Client {
	return &Client{
		baseURL:    "https://registry.modelcontextprotocol.io",
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// FetchAll retrieves all servers with pagination
func (c *Client) FetchAll(ctx context.Context) ([]Server, error) {
	var allServers []Server
	var cursor *string

	for {
		resp, err := c.FetchPage(ctx, cursor, 100)
		if err != nil {
			return nil, err
		}

		// Unwrap servers from their wrappers
		for _, wrapper := range resp.Servers {
			server := wrapper.Server
			// Copy IsLatest from metadata
			if wrapper.Meta != nil && wrapper.Meta.Official != nil {
				server.IsLatest = wrapper.Meta.Official.IsLatest
			}
			allServers = append(allServers, server)
		}

		if resp.Metadata == nil || resp.Metadata.NextCursor == nil {
			break
		}
		cursor = resp.Metadata.NextCursor
	}

	return allServers, nil
}

// FetchPage retrieves a single page of servers
func (c *Client) FetchPage(ctx context.Context, cursor *string, limit int) (*ServerListResponse, error) {
	u, _ := url.Parse(c.baseURL + "/v0/servers")
	q := u.Query()
	q.Set("limit", fmt.Sprintf("%d", limit))
	if cursor != nil {
		q.Set("cursor", *cursor)
	}
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("registry API returned status %d", resp.StatusCode)
	}

	var result ServerListResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Search searches for servers by keyword, fetching all results with pagination
func (c *Client) Search(ctx context.Context, query string) ([]Server, error) {
	var allServers []Server
	var cursor *string

	for {
		u, _ := url.Parse(c.baseURL + "/v0/servers")
		q := u.Query()
		q.Set("search", query)
		q.Set("limit", "100")
		if cursor != nil {
			q.Set("cursor", *cursor)
		}
		u.RawQuery = q.Encode()

		req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
		if err != nil {
			return nil, err
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer func() { _ = resp.Body.Close() }()

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("registry API returned status %d", resp.StatusCode)
		}

		var result ServerListResponse
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return nil, err
		}

		// Unwrap servers from their wrappers
		for _, wrapper := range result.Servers {
			server := wrapper.Server
			// Copy IsLatest from metadata
			if wrapper.Meta != nil && wrapper.Meta.Official != nil {
				server.IsLatest = wrapper.Meta.Official.IsLatest
			}
			allServers = append(allServers, server)
		}

		if result.Metadata == nil || result.Metadata.NextCursor == nil {
			break
		}
		cursor = result.Metadata.NextCursor
	}

	return allServers, nil
}

// GetByID retrieves a specific server by ID
func (c *Client) GetByID(ctx context.Context, id string) (*Server, error) {
	u := fmt.Sprintf("%s/v0/servers/%s", c.baseURL, url.PathEscape(id))

	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("server %s not found", id)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("registry API returned status %d", resp.StatusCode)
	}

	var server Server
	if err := json.NewDecoder(resp.Body).Decode(&server); err != nil {
		return nil, err
	}

	return &server, nil
}
