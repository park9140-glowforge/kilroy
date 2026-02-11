package gogs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
)

type Client struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

func NewClient(baseURL, token string) *Client {
	return &Client{
		BaseURL:    baseURL,
		Token:      token,
		HTTPClient: &http.Client{},
	}
}

func (c *Client) RepoExists(owner, repo string) (bool, error) {
	url := fmt.Sprintf("%s/api/v1/repos/%s/%s", c.BaseURL, owner, repo)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("Authorization", "token "+c.Token)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return true, nil
	}
	if resp.StatusCode == http.StatusNotFound {
		return false, nil
	}

	return false, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
}

func (c *Client) CreateRepo(owner, repo string) (string, error) {
	url := fmt.Sprintf("%s/api/v1/user/repos", c.BaseURL)
	payload := map[string]string{
		"name": repo,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "token "+c.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("failed to create repo: %d", resp.StatusCode)
	}

	var result struct {
		CloneURL string `json:"clone_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	return result.CloneURL, nil
}

func (c *Client) EnsureRepo(owner, repo string) (string, error) {
	exists, err := c.RepoExists(owner, repo)
	if err != nil {
		return "", err
	}

	if exists {
		// Construct the clone URL assuming standard Gogs format
		// In a real app we might want to fetch the repo details to get the exact URL
		return fmt.Sprintf("%s/%s/%s.git", c.BaseURL, owner, repo), nil
	}

	return c.CreateRepo(owner, repo)
}

func (c *Client) PushInitialCommit(repoPath, remoteURL string) error {
	commands := [][]string{
		{"git", "init"},
		{"git", "remote", "add", "origin", remoteURL},
		{"git", "add", "."},
		{"git", "commit", "-m", "Initial commit", "--no-gpg-sign"}, // Disable GPG sign for automated commits to avoid issues
		{"git", "push", "-u", "origin", "master"},
	}

	for _, args := range commands {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = repoPath
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("command %v failed: %w", args, err)
		}
	}
	return nil
}
