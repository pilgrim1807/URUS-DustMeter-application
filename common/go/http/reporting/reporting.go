package reporting

import (
	"encoding/json"
	"strings"
)

// Endpoint ...
type Endpoint struct {
	URL      string `json:"url"`
	Priority int    `json:"priority"`
}

// Group ...
type Group struct {
	Group     string     `json:"group"`
	MaxAge    int        `json:"max_age"`
	Endpoints []Endpoint `json:"endpoints"`
}

// Config ...
type Config struct {
	groups []Group
}

// New ...
func New() *Config {
	return &Config{}
}

// NewFromString allows to create Config from string for editing or validation
func NewFromString(s string) (*Config, error) {
	cfg := "[" + s + "]"
	var rc []Group
	return &Config{groups: rc}, json.Unmarshal([]byte(cfg), &rc)
}

// AddGroup ...
func (c *Config) AddGroup(name string, maxAge int, endpoints ...Endpoint) *Config {
	c.groups = append(c.groups, Group{
		Group:     name,
		MaxAge:    maxAge,
		Endpoints: endpoints,
	})

	return c
}

func (c *Config) String() (string, error) {
	j, err := json.Marshal(c.groups)
	if err != nil {
		return "", err
	}

	return strings.TrimSuffix(strings.TrimPrefix(string(j), "["), "]"), nil
}

// NewEndpoint ...
func NewEndpoint(url string, priority int) Endpoint {
	return Endpoint{
		URL:      url,
		Priority: priority,
	}
}
