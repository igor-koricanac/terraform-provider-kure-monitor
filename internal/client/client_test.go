package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestResolveUserIdentifier(t *testing.T) {
	users := []User{
		{ID: 1, Username: "alice", Email: "Alice@Company.com", Role: "member"},
		{ID: 2, Username: "bob", Email: "bob@company.com", Role: "admin"},
	}

	if u, ok := ResolveUserIdentifier(users, "alice@company.com"); !ok || u.ID != 1 {
		t.Fatalf("expected alice by case-insensitive email, got %+v %v", u, ok)
	}
	if u, ok := ResolveUserIdentifier(users, "bob"); !ok || u.ID != 2 {
		t.Fatalf("expected bob by username, got %+v %v", u, ok)
	}
	if _, ok := ResolveUserIdentifier(users, "unknown@company.com"); ok {
		t.Fatal("expected unknown user to return false")
	}
}

func TestClientTeamsAndUsers(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/admin/teams":
			_ = json.NewEncoder(w).Encode(Team{
				ID: 10, Name: "payments", AccessLevel: "write",
				Namespaces: []string{"payments-prod"}, Tabs: []string{"pod_monitoring"},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/admin/teams/10":
			_ = json.NewEncoder(w).Encode(Team{
				ID: 10, Name: "payments", AccessLevel: "write",
				Namespaces: []string{"payments-prod"}, Tabs: []string{"pod_monitoring"},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/api/admin/users":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(User{
				ID: 42, Username: "alice", Email: "alice@company.com", Role: "member",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := New(srv.URL, "test-token", false)
	ctx := context.Background()

	team, err := c.CreateTeam(ctx, TeamRequest{Name: "payments", AccessLevel: "write"})
	if err != nil || team.ID != 10 {
		t.Fatalf("CreateTeam failed: %+v %v", team, err)
	}

	got, err := c.GetTeam(ctx, 10)
	if err != nil || got.Name != "payments" {
		t.Fatalf("GetTeam failed: %+v %v", got, err)
	}

	u, err := c.CreateUser(ctx, CreateUserRequest{
		Username: "alice", Email: "alice@company.com", Password: "password123", Role: "member",
	})
	if err != nil || u.ID != 42 {
		t.Fatalf("CreateUser failed: %+v %v", u, err)
	}
}
