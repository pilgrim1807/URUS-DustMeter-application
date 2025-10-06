package reporting

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBuild(t *testing.T) {
	r := require.New(t)

	c, err := New().
		AddGroup(
			"default", 60*24*60,
			NewEndpoint("https://example.com", 1),
		).
		String()

	r.NoError(err)
	r.Equal(
		`{"group":"default","max_age":86400,"endpoints":[{"url":"https://example.com","priority":1}]}`,
		c)
}

func TestNewFromString(t *testing.T) {
	r := require.New(t)

	sample := `{"group":"default","max_age":86400,"endpoints":[{"url":"https://example.com","priority":1}]}`

	c, err := NewFromString(sample)
	r.NoError(err)

	s, err := c.String()
	r.NoError(err)

	r.Equal(sample, s)
}

func TestNewFromStringInvalid(t *testing.T) {
	r := require.New(t)

	// Brackets on top
	sample := `[{"group":"default","max_age":86400,"endpoints":[{"url":"https://example.com","priority":1}]}]`

	_, err := NewFromString(sample)
	r.Error(err)
}
