package github

import (
	"fmt"
	"regexp"
)

var (
	goPkgInRegex = regexp.MustCompile(`(?i)^gopkg.in(\/([a-z0-9_-]+))?(\/([a-z0-9_-]+))((\.)(v[0-9]+))?$`)
)

// TranslateGopkgInToGithubRepository translates gopkg.in repository name to github repository name
func TranslateGopkgInToGithubRepository(gopkgin string) (string, error) {
	result := goPkgInRegex.FindStringSubmatch(gopkgin)
	if len(result) < 4 {
		return "", fmt.Errorf("mailformed repository name, not a gopkg.in repository?")
	}

	var (
		username   = result[2]
		repository = result[4]
	)

	if username == "" {
		username = fmt.Sprintf("go-%s", repository)
	}

	return fmt.Sprintf("github.com/%s/%s", username, repository), nil
}
