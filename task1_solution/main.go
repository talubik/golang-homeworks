package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

type Info struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Stars       uint      `json:"stargazers_count"`
	Forks       uint      `json:"forks"`
	CreatedAt   time.Time `json:"created_at"`
}

func parseInput(arg string) (string, string, error) {
    parts := strings.SplitN(arg, "/", 2)
    if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
        return "", "", fmt.Errorf("incorrect format: %s", arg)
    }
    return parts[0], parts[1], nil
}

func fetchRepoInfo(baseURL, owner, repo string) (*Info, error) {
    url := fmt.Sprintf("%s/repos/%s/%s", baseURL, owner, repo)
    response, err := http.Get(url)
    if err != nil {
        return nil, fmt.Errorf("request error: %w", err)
    }
    defer response.Body.Close()

    if response.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("GitHub API error: %s", response.Status)
    }

    var info Info
    if err := json.NewDecoder(response.Body).Decode(&info); err != nil {
        return nil, fmt.Errorf("error decoding JSON: %w", err)
    }
    return &info, nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go owner/repo")
		os.Exit(1)
	}
	owner, repo, err := parseInput(os.Args[1])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	info, err := fetchRepoInfo("https://api.github.com", owner, repo)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Printf("Name: %s\n", info.Name)
	fmt.Printf("Description: %s\n", info.Description)
	fmt.Printf("Stars: %d\n", info.Stars)
	fmt.Printf("Forks: %d\n", info.Forks)
	fmt.Printf("Created At: %s\n", info.CreatedAt.Format("02 Jan 2006"))
}

