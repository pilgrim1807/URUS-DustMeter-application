package phabricator

import (
	"context"
	"net/url"
)

// Diffusion is a service
type Diffusion service

// GetAllActiveRepos gives you all repos from your phab
func (c *Diffusion) GetAllActiveRepos(ctx context.Context) (*RepoSearchResult, error) {
	req, err := c.client.newRequest("POST", "diffusion.repository.search",
		url.Values{
			"queryKey": {"active"},
		})
	if err != nil {
		return nil, err
	}
	res := &RepoSearchResult{}
	if err = c.client.Do(ctx, req, res); err != nil {
		return nil, err
	}
	return res, nil
}

// RepoSearchResult stores info from search
type RepoSearchResult struct {
	Data []RepoData `json:"data"`
}

// RepoData stores data about repo
type RepoData struct {
	ID     uint       `json:"id"`
	Fields RepoFields `json:"fields"`
}

// RepoFields stores info about repo
type RepoFields struct {
	Name string `json:"name"`
}
