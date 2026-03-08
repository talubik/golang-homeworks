package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestParseInput(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		expectedOwner string
		expectedRepo  string
		expectedErr   bool
	}{
		{"valid input", "golang/go", "golang", "go", false},
		{"empty owner", "/go", "", "", true},
		{"empty repo", "golang/", "", "", true},
		{"no slash", "golang", "", "", true},
		{"empty string", "", "", "", true},
		{"multiple slashes", "a/b/c", "a", "b/c", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			owner, repo, err := parseInput(tt.input)
			if (err != nil) != tt.expectedErr {
				t.Errorf("parseInput(%q): err = %v, expectedErr = %v", tt.input, err, tt.expectedErr)
			}
			if owner != tt.expectedOwner || repo != tt.expectedRepo {
				t.Errorf("parseInput(%q) = (%q, %q), expected (%q, %q)", tt.input, owner, repo, tt.expectedOwner, tt.expectedRepo)
			}
		})
	}
}

func TestFetchRepoInfo(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/test/repo":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"name":             "fp25",
				"description":      "I LOVE OCAML",
				"stargazers_count": 42,
				"forks":            10,
				"created_at":       "2024-01-15T00:00:00Z",
			})
		case "/repos/test/bad-json":
			_, _ = w.Write([]byte("not json"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	t.Run("success", func(t *testing.T) {
		info, err := fetchRepoInfo(server.URL, "test", "repo")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if info.Name != "fp25" {
			t.Errorf("Name = %q, expected %q", info.Name, "fp25")
		}
		if info.Description != "I LOVE OCAML" {
			t.Errorf("Description = %q, expected %q", info.Description, "I LOVE OCAML")
		}
		if info.Stars != 42 {
			t.Errorf("Stars = %d, expected %d", info.Stars, 42)
		}
		if info.Forks != 10 {
			t.Errorf("Forks = %d, expected %d", info.Forks, 10)
		}
	})

	t.Run("not found", func(t *testing.T) {
		_, err := fetchRepoInfo(server.URL, "not", "found")
		if err == nil {
			t.Error("expected error for 404")
		}
	})

	t.Run("invalid json", func(t *testing.T) {
		_, err := fetchRepoInfo(server.URL, "test", "bad-json")
		if err == nil {
			t.Error("expected error for invalid JSON")
		}
	})

	t.Run("invalid url", func(t *testing.T) {
		_, err := fetchRepoInfo("http://invalid-host-that-does-not-exist.test", "a", "b")
		if err == nil {
			t.Error("expected error for bad URL")
		}
	})
}
