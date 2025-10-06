package github

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCommitAll(t *testing.T) {
	r := require.New(t)

	c := Commit{
		SHA:        "deadbeaf",
		Message:    "test commit message title\n\ntest commit message descrion\nwith multiline\n-- \nAuthor, with love\n",
		username:   "testusername",
		repository: "testrepository",
	}

	title := c.GetCommitTitle()
	r.Equal("test commit message title", title)

	url := c.GetURL()
	r.Equal("https://github.com/testusername/testrepository/commit/deadbeaf", url)
}

func TestGetHistoryByRange(t *testing.T) {
	r := require.New(t)

	commits := []Commit{
		{
			SHA:     "deadbeef",
			Message: "test #1",
		},
		{
			SHA:     "deadpork",
			Message: "test #2",
		},
		{
			SHA:     "deadturkey",
			Message: "test #3",
		},
	}

	cmts, ok := GetHistoryByRange(commits, "deadturkey", "deadbeef")
	r.True(ok)
	r.Equal([]Commit{
		{
			SHA:     "deadbeef",
			Message: "test #1",
		},
		{
			SHA:     "deadpork",
			Message: "test #2",
		},
	}, cmts)
}

func TestGetHeadCommit(t *testing.T) {
	r := require.New(t)

	commits := []Commit{
		{
			SHA:     "deadbeef",
			Message: "test #1",
		},
		{
			SHA:     "deadpork",
			Message: "test #2",
		},
		{
			SHA:     "deadturkey",
			Message: "test #3",
		},
	}

	cmt, err := GetHeadCommit(commits)
	r.NoError(err)
	r.Equal(&Commit{
		SHA:     "deadbeef",
		Message: "test #1",
	}, cmt)
}
