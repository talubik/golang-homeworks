package adapter

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/talubik/golang-homeworks/task2_solution/services/collector/internal/domain"
)

type GHAdapter struct {
	client *http.Client
}

func NewGHAdapter(client *http.Client) *GHAdapter {
	return &GHAdapter{client: client}
}

type GHResponse struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Stars       int    `json:"stargazers_count"`
	Forks       int    `json:"forks_count"`
	CreatedAt   string `json:"created_at"`
}

func (a *GHAdapter) GetRepoInfo(owner, repo string) (*domain.Repo, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s", owner, repo)
	resp, err := a.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch repo info: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("repository not found")
	} else if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var ghResp GHResponse
	if err := json.NewDecoder(resp.Body).Decode(&ghResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &domain.Repo{
		Name:        ghResp.Name,
		Description: ghResp.Description,
		Stars:       ghResp.Stars,
		Forks:       ghResp.Forks,
		CreatedAt:   formatTime(ghResp.CreatedAt),
	}, nil
}

func formatTime(s string) string {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return s
	}
	moscow := time.FixedZone("MSK", 3*60*60)
	return t.In(moscow).Format("02.01.2006 15:04:05 MSK")
}
