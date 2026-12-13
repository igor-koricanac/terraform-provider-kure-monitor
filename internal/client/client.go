package client

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client talks to the Kure Monitor REST API.
type Client struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

// New creates a new Kure Monitor API client.
func New(endpoint, token string, insecure bool) *Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if insecure {
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec
	}
	return &Client{
		BaseURL: strings.TrimRight(endpoint, "/"),
		Token:   token,
		HTTPClient: &http.Client{
			Timeout:   30 * time.Second,
			Transport: transport,
		},
	}
}

// APIError represents an HTTP error returned by Kure Monitor.
type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("kure-monitor API error (status %d): %s", e.StatusCode, e.Body)
}

// IsNotFound returns true if the error is a 404.
func IsNotFound(err error) bool {
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.StatusCode == http.StatusNotFound
	}
	return false
}

func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, bodyReader)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("X-Service-Token", c.Token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("request %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &APIError{StatusCode: resp.StatusCode, Body: strings.TrimSpace(string(respBytes))}
	}

	if out != nil && len(respBytes) > 0 {
		if err := json.Unmarshal(respBytes, out); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}

// --- Teams ---

type TeamMember struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}

type Team struct {
	ID            int64        `json:"id"`
	Name          string       `json:"name"`
	Description   string       `json:"description"`
	AccessLevel   string       `json:"access_level"`
	AllNamespaces bool         `json:"all_namespaces"`
	Namespaces    []string     `json:"namespaces"`
	Tabs          []string     `json:"tabs"`
	Members       []TeamMember `json:"members"`
}

type TeamRequest struct {
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	AccessLevel   string   `json:"access_level"`
	AllNamespaces bool     `json:"all_namespaces"`
	Namespaces    []string `json:"namespaces"`
	Tabs          []string `json:"tabs"`
}

func (c *Client) ListTeams(ctx context.Context) ([]Team, error) {
	var teams []Team
	if err := c.do(ctx, http.MethodGet, "/api/admin/teams", nil, &teams); err != nil {
		return nil, err
	}
	return teams, nil
}

func (c *Client) GetTeam(ctx context.Context, id int64) (*Team, error) {
	var team Team
	if err := c.do(ctx, http.MethodGet, fmt.Sprintf("/api/admin/teams/%d", id), nil, &team); err != nil {
		return nil, err
	}
	return &team, nil
}

func (c *Client) CreateTeam(ctx context.Context, req TeamRequest) (*Team, error) {
	var team Team
	if err := c.do(ctx, http.MethodPost, "/api/admin/teams", req, &team); err != nil {
		return nil, err
	}
	return &team, nil
}

func (c *Client) UpdateTeam(ctx context.Context, id int64, req TeamRequest) (*Team, error) {
	var team Team
	if err := c.do(ctx, http.MethodPut, fmt.Sprintf("/api/admin/teams/%d", id), req, &team); err != nil {
		return nil, err
	}
	return &team, nil
}

func (c *Client) DeleteTeam(ctx context.Context, id int64) error {
	return c.do(ctx, http.MethodDelete, fmt.Sprintf("/api/admin/teams/%d", id), nil, nil)
}

func (c *Client) AddTeamMember(ctx context.Context, teamID, userID int64) error {
	payload := map[string]int64{"user_id": userID}
	return c.do(ctx, http.MethodPost, fmt.Sprintf("/api/admin/teams/%d/members", teamID), payload, nil)
}

func (c *Client) RemoveTeamMember(ctx context.Context, teamID, userID int64) error {
	return c.do(ctx, http.MethodDelete, fmt.Sprintf("/api/admin/teams/%d/members/%d", teamID, userID), nil, nil)
}

// --- Users ---

type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}

type CreateUserRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

func (c *Client) ListUsers(ctx context.Context) ([]User, error) {
	var users []User
	if err := c.do(ctx, http.MethodGet, "/api/admin/users", nil, &users); err != nil {
		return nil, err
	}
	return users, nil
}

func (c *Client) GetUser(ctx context.Context, id int64) (*User, error) {
	var user User
	if err := c.do(ctx, http.MethodGet, fmt.Sprintf("/api/admin/users/%d", id), nil, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (c *Client) CreateUser(ctx context.Context, req CreateUserRequest) (*User, error) {
	var user User
	if err := c.do(ctx, http.MethodPost, "/api/admin/users", req, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (c *Client) UpdateUserRole(ctx context.Context, id int64, role string) (*User, error) {
	var user User
	if err := c.do(ctx, http.MethodPatch, fmt.Sprintf("/api/admin/users/%d", id), map[string]string{"role": role}, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (c *Client) DeleteUser(ctx context.Context, id int64) error {
	return c.do(ctx, http.MethodDelete, fmt.Sprintf("/api/admin/users/%d", id), nil, nil)
}

// ResolveUserIdentifier finds a user by email (case-insensitive) or username.
func ResolveUserIdentifier(users []User, identifier string) (*User, bool) {
	needle := strings.TrimSpace(identifier)
	needleLower := strings.ToLower(needle)
	for i := range users {
		if users[i].Email != "" && strings.ToLower(users[i].Email) == needleLower {
			return &users[i], true
		}
		if users[i].Username == needle {
			return &users[i], true
		}
	}
	return nil, false
}
