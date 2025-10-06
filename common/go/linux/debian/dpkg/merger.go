package dpkg

import (
	"fmt"
	"strings"

	"github.com/pkg/errors"
)

// Merge allows to merge multiple debian control files with automatic deduplication
// of their contents
func Merge(ins ...[]byte) ([]byte, error) {
	index := make(map[string]map[string]string)
	for _, in := range ins {
		pkgs, err := Lex(in)
		if err != nil {
			return nil, err
		}

		for _, pkg := range pkgs {
			pkgName, ok := pkg["Package"]
			if !ok {
				return nil, errors.New("malformed package: no package field found")
			}

			index[pkgName] = pkg
		}
	}

	var out []byte
	for _, pkg := range index {
		for k, v := range pkg {
			switch k {
			case "Conffiles":
				parts := strings.Split(v, " ")
				if len(parts)%2 != 0 {
					return nil, errors.Errorf("unexpected conffiles format: package name=%s", pkg)
				}
				out = append(out, []byte("Conffiles:\n")...)
				for i := 0; i < len(parts); i += 2 {
					file := parts[i]
					checksum := parts[i+1]

					out = append(out, []byte(fmt.Sprintf(" %s %s\n", file, checksum))...)
				}
			case "Description":
				v = strings.ReplaceAll(v, " . ", "\n .\n ")
				out = append(out, []byte(fmt.Sprintf("%s: %s\n", k, v))...)
			default:
				out = append(out, []byte(fmt.Sprintf("%s: %s\n", k, v))...)
			}
		}
		out = append(out, []byte("\n")...)
	}
	return out, nil
}
