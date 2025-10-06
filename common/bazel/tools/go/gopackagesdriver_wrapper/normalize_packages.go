package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/pkg/errors"
)

func normalizePackages(pkgs []string, workspaceDir string) ([]string, error) {
	res := []string{}
	for _, pkg := range pkgs {
		if strings.HasPrefix(pkg, "/") {
			pkg = filepath.Clean(pkg)
			relPath, err := filepath.Rel(workspaceDir, pkg)
			if err != nil {
				return nil, errors.Wrapf(err, "failed to normalize package '%s'", pkg)
			}
			res = append(res, fmt.Sprintf("%s/%s", RootPackage, relPath))
		} else {
			res = append(res, pkg)
		}
	}

	return res, nil
}
