package github

import (
	"errors"
	"fmt"
	"strings"
)

// Commit type
type Commit struct {
	SHA        string
	Message    string
	username   string
	repository string
}

// GetCommitTitle returns the commit title
func (c *Commit) GetCommitTitle() string {
	cmtMessage := strings.SplitN(c.Message, "\n", 2)
	return cmtMessage[0]
}

// GetURL returns URL to github commit
func (c *Commit) GetURL() string {
	return fmt.Sprintf(
		"https://github.com/%s/%s/commit/%s",
		c.username, c.repository, c.SHA,
	)
}

// GetHeadCommit returns the first commit in history safely
func GetHeadCommit(commits []Commit) (*Commit, error) {
	if len(commits) > 0 {
		return &commits[0], nil
	}
	return nil, errors.New("empty commits list was provided: there's no HEAD somehow o_O")
}

// GetHistoryByRange returns a slice of commit messages in range
func GetHistoryByRange(commits []Commit, fromSHA, toSHA string) ([]Commit, bool) {
	var (
		history     []Commit
		inRange     bool
		isFromFound bool
	)

	for _, commit := range commits {
		if commit.SHA == toSHA {
			inRange = true
		}

		if commit.SHA == fromSHA {
			isFromFound = true
			break
		}

		if inRange {
			history = append(history, Commit{
				SHA:        commit.SHA,
				Message:    commit.Message,
				username:   commit.username,
				repository: commit.repository,
			})
		}
	}

	return history, isFromFound
}
