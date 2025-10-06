package images

import (
	"archive/tar"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

type cfg struct {
	Config string `json:"Config"`
}

// ExtractID returns image ID from exported docker image
func ExtractID(image string) (string, error) {
	manifest, err := readImageManifest(image)
	if err != nil {
		return "", err
	}

	var img []cfg

	err = json.Unmarshal(manifest, &img)
	if err != nil {
		return "", err
	}

	if len(img) == 0 {
		return "", errors.New("invalid manifest")
	}

	id := strings.ReplaceAll(img[0].Config, ".json", "")
	return id, nil
}

func readImageManifest(image string) ([]byte, error) {
	f, err := os.Open(image)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	reader := tar.NewReader(f)

	for {
		hdr, err := reader.Next()
		if err == io.EOF {
			return nil, fmt.Errorf("manifest.json not found in %s", image)
		}

		if err != nil {
			return nil, err
		}

		if hdr.Name == "manifest.json" {
			manifest := make([]byte, hdr.Size)
			_, err = reader.Read(manifest)
			if err != nil && err != io.EOF {
				return nil, err
			}
			return manifest, nil
		}
	}
}
