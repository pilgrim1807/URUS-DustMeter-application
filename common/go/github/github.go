package github

import (
	"fmt"
	"regexp"
	"strings"

	"urus.city/common/go/http/client"
)

var (
	githubRepoNameRegexp = regexp.MustCompile(`(?i)^(https:\/\/)?github\.com\/([a-z0-9_-]+)\/([a-z0-9\._-]+)(\.git)?$`)
)

// Client type
type Client struct {
	cli client.Client
}

// New creates new *Client instance
func New(username, token string) *Client {
	return NewWithEndpoint(username, token, "https://api.github.com")
}

// NewWithEndpoint ...
func NewWithEndpoint(username, token, endpoint string) *Client {
	return &Client{
		cli: client.New().
			Base(endpoint).
			BasicAuth(username, token).
			JSON(),
	}
}

// GetCommits retrives commits list via GitHub API
func (c *Client) GetCommits(repositoryURL string) (commits []Commit, err error) {
	result := githubRepoNameRegexp.FindStringSubmatch(repositoryURL)
	if len(result) < 4 {
		return nil, fmt.Errorf("mailformed repository name, not a GitHub repository?")
	}

	var (
		userName       = result[2]
		repositoryName = strings.TrimSuffix(result[3], ".git")
	)

	type commitDTO struct {
		SHA    string `json:"sha"`
		Commit struct {
			Message string `json:"message"`
		} `json:"commit"`
	}

	cdtos := []commitDTO{}
	err = c.cli.
		Get("/repos/%s/%s/commits", userName, repositoryName).
		Do(nil, &cdtos, nil)
	if err != nil {
		return nil, err
	}

	for _, cdto := range cdtos {
		commits = append(commits, Commit{
			SHA:     cdto.SHA,
			Message: cdto.Commit.Message,
		})
	}

	return commits, nil
}
