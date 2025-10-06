package data

// Data provides an easy way to work with data from bazel
// Previously it was required to pass relative path to the apps
// using static files from file system in following way: ../../../../blah/data/file.cql
// which is a totally painful way, Data function allows to get valid path from
// monorepo-relative path like the following: `path := Data("blah/data/file.cql")`

import (
	"os"
	"path/filepath"

	log "github.com/sirupsen/logrus"
)

const defaultStaticPathPrefix = "/app"

// Path return full path for artefact provided as a relative path
// The path should be provided in relation to the workspace root
// Moto: Stop calculating the amount of .. for bazel artifacts!
func Path(path string) string {
	workspaceName := os.Getenv("TEST_WORKSPACE")

	if dir := os.Getenv("TEST_SRCDIR"); dir != "" {
		log.Tracef("Use TEST_SRCDIR = %v", dir)
		return filepath.Join(dir, workspaceName, path)
	}

	if dir := os.Getenv("PWD"); dir != "" {
		log.Tracef("Use PWD = %v", dir)
		return filepath.Join(dir, path)
	}

	log.Tracef("Use static path = %v", staticPathPrefix())
	return filepath.Join(staticPathPrefix(), path)
}

// MustPath does exactly the same as Data but panics on any error
// accessing the data path
func MustPath(path string) string {
	p := Path(path)
	_, err := os.Stat(p)
	if err != nil {
		panic(err)
	}
	return p
}

func staticPathPrefix() string {
	staticPathPrefix := os.Getenv("DATA_STATIC_PATH_PREFIX")
	if staticPathPrefix != "" {
		return staticPathPrefix
	}
	return defaultStaticPathPrefix
}
