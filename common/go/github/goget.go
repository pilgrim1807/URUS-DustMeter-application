package github

import (
	"errors"
	"net/http"
	"strings"

	"golang.org/x/net/html"
)

// TranslateGoPackageToGithubRepository translates custom package urls like:
// * golang.org/....
// * cloud.google.com/go
// * go.opencensus.org
// * etc.
func TranslateGoPackageToGithubRepository(importpath string) (string, error) {
	req, err := http.NewRequest("GET", "https://"+importpath+"?go-get=1", nil)
	if err != nil {
		return "", err
	}

	c := http.Client{}
	resp, err := c.Do(req)
	if err != nil {
		return "", err
	}

	doc, err := html.Parse(resp.Body)
	if err != nil {
		return "", err
	}

	var (
		f            func(*html.Node)
		githubSource string
	)
	f = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "meta" {
			srcs, ok := extractGoSource(n, "go-source")
			if ok {
				sources := strings.Split(srcs, " ")
				for _, source := range sources {
					source = strings.TrimSuffix(source, "/")
					if githubRepoNameRegexp.MatchString(source) {
						githubSource = source
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(doc)

	if githubSource != "" {
		return githubSource, nil
	}
	return "", errors.New("GitHub source not found")
}

func extractGoSource(t *html.Node, prop string) (content string, ok bool) {
	for _, attr := range t.Attr {
		if attr.Key == "name" && attr.Val == prop {
			ok = true
		}
		if attr.Key == "content" {
			content = attr.Val
		}
	}
	return
}
